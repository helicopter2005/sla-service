package ru.sla.engineer

import android.Manifest
import android.app.Activity
import android.content.Context
import android.content.Intent
import android.graphics.Color
import android.graphics.drawable.GradientDrawable
import android.location.Location
import android.location.LocationListener
import android.location.LocationManager
import android.os.Bundle
import android.os.Build
import android.os.Looper
import android.view.Gravity
import android.view.WindowInsets
import android.widget.Button
import android.widget.LinearLayout
import android.widget.TextView
import android.widget.Toast
import com.google.gson.Gson
import com.google.gson.JsonObject
import kotlinx.coroutines.MainScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.cancel
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.maplibre.android.MapLibre
import org.maplibre.android.camera.CameraUpdateFactory
import org.maplibre.android.geometry.LatLng
import org.maplibre.android.geometry.LatLngBounds
import org.maplibre.android.maps.MapView
import org.maplibre.android.maps.MapLibreMap
import org.maplibre.android.maps.Style
import org.maplibre.android.style.sources.GeoJsonSource
import java.util.Locale

class RouteMapActivity : Activity(), LocationListener {
    private val scope = MainScope()
    private val gson = Gson()
    private lateinit var mapView: MapView
    private lateinit var manager: LocationManager
    private lateinit var status: TextView
    private var map: MapLibreMap? = null
    private var latest: Location? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        val shift = runCatching { gson.fromJson(intent.getStringExtra("shift"), Shift::class.java) }.getOrNull()
        val visit = shift?.orders?.firstOrNull { it.order == intent.getStringExtra("order") }
        val query = if (shift != null && visit != null) shift.routeTo(visit) else null
        if (shift == null || visit == null || query == null) { finish(); return }
        MapLibre.getInstance(this)
        manager = getSystemService(LocationManager::class.java)
        val root = LinearLayout(this).apply {
            orientation = LinearLayout.VERTICAL
            setBackgroundColor(Color.WHITE)
        }
        root.setOnApplyWindowInsetsListener { view, insets ->
            if (Build.VERSION.SDK_INT >= 30) {
                val bars = insets.getInsets(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout())
                view.setPadding(bars.left, bars.top, bars.right, bars.bottom)
            } else view.setPadding(insets.systemWindowInsetLeft, insets.systemWindowInsetTop, insets.systemWindowInsetRight, insets.systemWindowInsetBottom)
            insets
        }
        val header = LinearLayout(this).apply { gravity = Gravity.CENTER_VERTICAL; setPadding(dp(12), dp(8), dp(12), dp(8)) }
        header.addView(mapButton("Назад") { finish() })
        header.addView(TextView(this).apply { text = visit.address; textSize = 17f; setTextColor(Color.parseColor("#142E40")); setPadding(dp(12), 0, 0, 0) }, LinearLayout.LayoutParams(0, -2, 1f))
        root.addView(header)
        status = TextView(this).apply { text = "Загрузка карты и маршрута…"; textSize = 14f; setPadding(dp(16), dp(6), dp(16), dp(6)) }
        root.addView(status)
        mapView = MapView(this)
        root.addView(mapView, LinearLayout.LayoutParams(-1, 0, 1f))
        val footer = LinearLayout(this).apply { gravity = Gravity.CENTER_VERTICAL; setPadding(dp(12), dp(4), dp(12), dp(4)) }
        footer.addView(TextView(this).apply { text = "© OpenStreetMap contributors · OSRM\nЗелёные — визиты и база, оранжевая — выбранный визит, синяя — GPS"; textSize = 12f }, LinearLayout.LayoutParams(0, -2, 1f))
        footer.addView(mapButton("Я на карте") {
            if (!hasLocationPermission(this@RouteMapActivity)) requestPermissions(arrayOf(Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION), 1)
            else latest?.let { map?.animateCamera(CameraUpdateFactory.newLatLngZoom(LatLng(it.latitude, it.longitude), 16.0)) }
            ?: Toast.makeText(this, "Ожидание GPS", Toast.LENGTH_SHORT).show()
        })
        root.addView(footer)
        setContentView(root)
        mapView.onCreate(savedInstanceState)
        mapView.addOnDidFailLoadingMapListener { status.text = "Не удалось загрузить карту. Откройте маршрут повторно." }
        mapView.getMapAsync { ready ->
            map = ready
            ready.addOnMapClickListener { coordinate ->
                val hit = ready.queryRenderedFeatures(ready.projection.toScreenLocation(coordinate), "visits").firstOrNull()
                if (hit != null && hit.hasProperty("label")) {
                    Toast.makeText(this, hit.getStringProperty("label"), Toast.LENGTH_LONG).show()
                    true
                } else false
            }
            val repository = (application as EngineerApplication).repository
            scope.launch {
                val roads = async { repository.roads() }
                val route = async { repository.route(query) }
                val networkRoads = roads.await()
                val result = route.await()
                val points = shift.orders.mapNotNull { it.point.routePoint() } + query.points +
                    listOfNotNull(shift.depot.routePoint()) + result?.path?.geometry?.coordinates.orEmpty().mapNotNull { it.routePoint() }
                val styleJson = withContext(Dispatchers.Default) { mapStyle(networkRoads, shift, visit, result) }
                ready.setStyle(Style.Builder().fromJson(styleJson)) {
                    latest?.let(::onLocationChanged)
                    if (points.distinct().size > 1) {
                        val bounds = LatLngBounds.Builder().includes(points.map { LatLng(it.latitude, it.longitude) }).build()
                        ready.moveCamera(CameraUpdateFactory.newLatLngBounds(bounds, dp(42)))
                    }
                    else ready.moveCamera(CameraUpdateFactory.newLatLngZoom(LatLng(query.points.last().latitude, query.points.last().longitude), 15.0))
                    status.text = listOfNotNull(
                        result?.let { String.format(Locale("ru", "RU"), "%.1f км · %d мин%s", it.path.distance / 1000, kotlin.math.ceil(it.path.duration / 60).toInt(), if (it.mock) " · учебный маршрут" else "") } ?: "Маршрут недоступен",
                        if (networkRoads == null) "Дорожная подложка недоступна: запустите городской профиль SLA" else null
                    ).joinToString("\n")
                }
            }
        }
    }

    private fun mapStyle(roads: JsonObject?, shift: Shift, visit: Visit, route: RoutePreview?): String {
        fun feature(type: String, coordinates: Any, properties: Map<String, Any> = emptyMap()) = mapOf("type" to "Feature", "geometry" to mapOf("type" to type, "coordinates" to coordinates), "properties" to properties)
        fun collection(features: List<Any>) = mapOf("type" to "FeatureCollection", "features" to features)
        val empty = collection(emptyList())
        val markers = shift.orders.filter { it.point.routePoint() != null }.map {
            feature("Point", it.point, mapOf("selected" to (it.order == visit.order), "sequence" to it.sequence, "label" to "${it.sequence}. ${it.address} · ${statusLabel(it.status)}"))
        } + listOfNotNull(shift.depot.routePoint()?.let {
            feature("Point", shift.depot, mapOf("selected" to false, "sequence" to 0, "label" to shift.branch))
        })
        val sources = mapOf(
            "roads" to mapOf("type" to "geojson", "data" to (roads ?: empty), "attribution" to "© OpenStreetMap contributors"),
            "route" to mapOf("type" to "geojson", "data" to collection(listOfNotNull(route?.let { feature("LineString", it.path.geometry.coordinates) }))),
            "visits" to mapOf("type" to "geojson", "data" to collection(markers)),
            "gps" to mapOf("type" to "geojson", "data" to empty)
        )
        val layers = listOf(
            mapOf("id" to "background", "type" to "background", "paint" to mapOf("background-color" to "#daeae4")),
            mapOf("id" to "roads-edge", "type" to "line", "source" to "roads", "paint" to mapOf("line-color" to "#bfd4cf", "line-width" to 5)),
            mapOf("id" to "roads", "type" to "line", "source" to "roads", "paint" to mapOf("line-color" to "#ffffff", "line-width" to 3)),
            mapOf("id" to "route", "type" to "line", "source" to "route", "layout" to mapOf("line-cap" to "round", "line-join" to "round"), "paint" to mapOf("line-color" to "#006954", "line-width" to 5)),
            mapOf("id" to "visits", "type" to "circle", "source" to "visits", "paint" to mapOf("circle-color" to listOf("case", listOf("get", "selected"), "#e48923", "#006954"), "circle-radius" to listOf("case", listOf("get", "selected"), 9, 6), "circle-stroke-color" to "#ffffff", "circle-stroke-width" to 2)),
            mapOf("id" to "gps", "type" to "circle", "source" to "gps", "paint" to mapOf("circle-radius" to 8, "circle-color" to "#1976d2", "circle-stroke-color" to "#ffffff", "circle-stroke-width" to 2))
        )
        return gson.toJson(mapOf("version" to 8, "sources" to sources, "layers" to layers))
    }

    private fun startLocation() {
        if (!::manager.isInitialized || !hasLocationPermission(this)) return
        for (provider in listOf(LocationManager.GPS_PROVIDER, LocationManager.NETWORK_PROVIDER)) {
            runCatching { if (provider in manager.allProviders) manager.requestLocationUpdates(provider, 3000L, 0f, this, Looper.getMainLooper()) }
        }
    }

    override fun onLocationChanged(location: Location) {
        if (System.currentTimeMillis() - location.time > 120_000 || (latest?.time ?: 0) > location.time) return
        latest = location
        val geometry = mapOf("type" to "Point", "coordinates" to listOf(location.longitude, location.latitude))
        map?.style?.getSourceAs<GeoJsonSource>("gps")?.setGeoJson(gson.toJson(mapOf("type" to "Feature", "geometry" to geometry, "properties" to emptyMap<String, Any>())))
    }
    override fun onProviderEnabled(provider: String) = Unit
    override fun onProviderDisabled(provider: String) = Unit
    @Suppress("DEPRECATION") override fun onStatusChanged(provider: String?, status: Int, extras: Bundle?) = Unit
    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        startLocation()
    }
    override fun onStart() { super.onStart(); if (::mapView.isInitialized) mapView.onStart() }
    override fun onResume() { super.onResume(); if (::mapView.isInitialized) { mapView.onResume(); startLocation() } }
    override fun onPause() { if (::manager.isInitialized) manager.removeUpdates(this); if (::mapView.isInitialized) mapView.onPause(); super.onPause() }
    override fun onStop() { if (::mapView.isInitialized) mapView.onStop(); super.onStop() }
    override fun onLowMemory() { super.onLowMemory(); if (::mapView.isInitialized) mapView.onLowMemory() }
    override fun onSaveInstanceState(outState: Bundle) { super.onSaveInstanceState(outState); if (::mapView.isInitialized) mapView.onSaveInstanceState(outState) }
    override fun onDestroy() { scope.cancel(); if (::mapView.isInitialized) mapView.onDestroy(); super.onDestroy() }
    private fun dp(value: Int) = (value * resources.displayMetrics.density + .5f).toInt()
    private fun mapButton(label: String, action: () -> Unit) = Button(this).apply {
        text = label
        isAllCaps = false
        setTextColor(Color.parseColor("#006954"))
        background = GradientDrawable().apply { setColor(Color.parseColor("#E6F4EE")); cornerRadius = dp(12).toFloat() }
        setPadding(dp(12), dp(8), dp(12), dp(8))
        setOnClickListener { action() }
    }

    companion object {
        fun intent(context: Context, shift: Shift, order: String) = Intent(context, RouteMapActivity::class.java).putExtra("shift", Gson().toJson(shift)).putExtra("order", order)
    }
}
