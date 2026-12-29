package ru.sla.engineer

import android.Manifest
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.content.pm.ServiceInfo
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.os.Build
import android.os.Bundle
import android.os.IBinder
import android.os.Looper
import android.os.SystemClock
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.collect
import kotlinx.coroutines.launch

fun hasLocationPermission(context: Context): Boolean =
    context.checkSelfPermission(Manifest.permission.ACCESS_FINE_LOCATION) == PackageManager.PERMISSION_GRANTED ||
        context.checkSelfPermission(Manifest.permission.ACCESS_COARSE_LOCATION) == PackageManager.PERMISSION_GRANTED

fun locationEnabled(context: Context): Boolean {
    val manager = context.getSystemService(LocationManager::class.java)
    return if (Build.VERSION.SDK_INT >= 28) manager.isLocationEnabled
    else manager.isProviderEnabled(LocationManager.GPS_PROVIDER) || manager.isProviderEnabled(LocationManager.NETWORK_PROVIDER)
}

class TrackingService : Service(), LocationListener {
    private val repository get() = (application as EngineerApplication).repository
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    private val manager get() = getSystemService(LocationManager::class.java)
    private var lastRecordedTime = 0L
    private var nextSampleAt = 0L
    private var startedAt = 0L
    private var trackedShift: String? = null

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val shift = repository.data.value.trackingShift()
        if (!hasLocationPermission(this) || !locationEnabled(this) || !repository.signedIn.value || shift == null) {
            stopSelf()
            return START_NOT_STICKY
        }
        if (repository.tracking.value) return START_NOT_STICKY
        trackedShift = shift
        startedAt = System.currentTimeMillis()
        try {
            if (Build.VERSION.SDK_INT >= 29) startForeground(1, notification(), ServiceInfo.FOREGROUND_SERVICE_TYPE_LOCATION)
            else startForeground(1, notification())
            var registered = false
            for (provider in listOf(LocationManager.GPS_PROVIDER, LocationManager.NETWORK_PROVIDER)) {
                try {
                    if (provider in manager.allProviders) {
                        manager.requestLocationUpdates(provider, 10_000L, 0f, this, Looper.getMainLooper())
                        registered = true
                    }
                } catch (_: IllegalArgumentException) { /* The device may not expose this provider. */ }
                catch (_: SecurityException) { /* Approximate permission may exclude GPS. */ }
            }
            if (!registered) {
                stopSelf()
                return START_NOT_STICKY
            }
        } catch (_: SecurityException) {
            stopSelf()
            return START_NOT_STICKY
        }
        repository.setTracking(true)
        scope.launch {
            while (true) {
                if (repository.data.value.trackingShift() != trackedShift || !repository.signedIn.value ||
                    !hasLocationPermission(this@TrackingService) || !locationEnabled(this@TrackingService)) {
                    stopSelf()
                    break
                }
                delay(15_000)
            }
        }
        scope.launch {
            repository.data.collect { if (it.trackingShift() != trackedShift) stopSelf() }
        }
        return START_NOT_STICKY
    }

    override fun onLocationChanged(location: Location) {
        val shift = trackedShift ?: return
        val elapsed = SystemClock.elapsedRealtime()
        if (elapsed < nextSampleAt || location.time <= lastRecordedTime || location.time < startedAt) return
        if (repository.enqueueLocation(shift, location)) {
            lastRecordedTime = location.time
            nextSampleAt = elapsed + 60_000
        }
    }

    override fun onProviderDisabled(provider: String) {
        if (!locationEnabled(this)) stopSelf()
    }

    override fun onProviderEnabled(provider: String) = Unit

    @Suppress("DEPRECATION")
    override fun onStatusChanged(provider: String?, status: Int, extras: Bundle?) = Unit

    private fun notification(): Notification {
        val channel = NotificationChannel("trip", "Поездка инженера", NotificationManager.IMPORTANCE_LOW)
        getSystemService(NotificationManager::class.java).createNotificationChannel(channel)
        val pending = PendingIntent.getActivity(this, 0, Intent(this, MainActivity::class.java), PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT)
        return Notification.Builder(this, "trip")
            .setSmallIcon(R.drawable.ic_location)
            .setContentTitle("SLA · Вы в пути")
            .setContentText("Геолокация передаётся во время поездки")
            .setContentIntent(pending)
            .setOngoing(true)
            .build()
    }

    override fun onDestroy() {
        manager.removeUpdates(this)
        scope.cancel()
        repository.setTracking(false)
        stopForeground(STOP_FOREGROUND_REMOVE)
        super.onDestroy()
    }
}
