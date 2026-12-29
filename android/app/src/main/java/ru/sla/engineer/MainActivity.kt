package ru.sla.engineer

import android.Manifest
import android.app.Activity
import android.app.AlertDialog
import android.content.Intent
import android.content.pm.PackageManager
import android.graphics.Color
import android.graphics.Typeface
import android.graphics.drawable.GradientDrawable
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.view.Gravity
import android.view.View
import android.view.WindowInsets
import android.widget.Button
import android.widget.LinearLayout
import android.widget.ProgressBar
import android.widget.ScrollView
import android.widget.TextView
import android.widget.Toast
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.flow.collect
import kotlinx.coroutines.launch
import java.time.Instant

class MainActivity : Activity() {
    private val repository get() = (application as EngineerApplication).repository
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    private val warm = Color.parseColor("#F4F7F8")
    private val ink = Color.parseColor("#142E40")
    private val muted = Color.parseColor("#5D7180")
    private val green = Color.parseColor("#006954")
    private val paleGreen = Color.parseColor("#E6F4EE")
    private val line = Color.parseColor("#DCE4E7")
    private lateinit var root: LinearLayout
    private lateinit var body: LinearLayout
    private lateinit var scroll: ScrollView
    private var resumed = false
    private var serviceRequested = false
    private var selectedShift: String? = null
    private var lastLoggedIn = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        selectedShift = savedInstanceState?.getString("shift")
        window.decorView.systemUiVisibility = View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR or View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR
        root = column().apply { setBackgroundColor(warm) }
        root.setOnApplyWindowInsetsListener { view, insets ->
            if (Build.VERSION.SDK_INT >= 30) {
                val bars = insets.getInsets(WindowInsets.Type.systemBars() or WindowInsets.Type.displayCutout())
                view.setPadding(bars.left, bars.top, bars.right, bars.bottom)
            } else view.setPadding(insets.systemWindowInsetLeft, insets.systemWindowInsetTop, insets.systemWindowInsetRight, insets.systemWindowInsetBottom)
            insets
        }
        setContentView(root)
        render()
        scope.launch { repository.data.collect { render(); ensureTracking() } }
        scope.launch { repository.signedIn.collect { render(); ensureTracking() } }
        scope.launch { repository.busy.collect { render() } }
        scope.launch { repository.tracking.collect { render() } }
    }

    override fun onResume() {
        super.onResume()
        resumed = true
        serviceRequested = repository.tracking.value
        ensureTracking()
        render()
        if (repository.signedIn.value) scope.launch { repository.sync(true) }
    }

    override fun onPause() { resumed = false; super.onPause() }
    override fun onDestroy() { scope.cancel(); super.onDestroy() }
    override fun onSaveInstanceState(outState: Bundle) {
        outState.putString("shift", selectedShift)
        super.onSaveInstanceState(outState)
    }

    private fun render() {
        val signedIn = repository.signedIn.value
        val preserveY = if (::scroll.isInitialized && lastLoggedIn == signedIn) scroll.scrollY else 0
        lastLoggedIn = signedIn
        root.removeAllViews()
        val header = row().apply {
            gravity = Gravity.CENTER_VERTICAL
            setPadding(dp(20), dp(10), dp(20), dp(10))
            setBackgroundColor(Color.WHITE)
        }
        val logo = text("SLA", 18, Color.WHITE, true).apply {
            gravity = Gravity.CENTER
            background = rounded(green, 13)
            layoutParams = LinearLayout.LayoutParams(dp(54), dp(45))
        }
        header.addView(logo)
        val title = column().apply { setPadding(dp(12), 0, 0, 0) }
        title.addView(text("Инженер", 20, ink, true))
        title.addView(text("Тюмень", 12, muted))
        header.addView(title, LinearLayout.LayoutParams(0, -2, 1f))
        if (signedIn) header.addView(button("Выйти", false) { confirmLogout() }, LinearLayout.LayoutParams(-2, dp(48)))
        root.addView(header)
        scroll = ScrollView(this).apply { isFillViewport = true; clipToPadding = false }
        body = column().apply { setPadding(dp(20), dp(24), dp(20), dp(28)) }
        scroll.addView(body)
        root.addView(scroll, LinearLayout.LayoutParams(-1, 0, 1f))
        if (signedIn) showPlan() else showLogin()
        val currentScroll = scroll
        currentScroll.post { currentScroll.scrollTo(0, preserveY) }
    }

    private fun showLogin() {
        space(body, 40)
        body.addView(text("Рабочий день\nинженера", 36, ink, true))
        space(body, 12)
        body.addView(text("Вход в систему SLA для работы с назначенными выездами и маршрутами.", 17, muted))
        space(body, 28)
        val panel = card()
        panel.addView(text("Вход сотрудника", 23, ink, true))
        space(panel, 10)
        panel.addView(text("Используйте свою учётную запись инженера Keycloak.", 15, muted))
        space(panel, 22)
        panel.addView(button(if (repository.busy.value) "Выполняется вход…" else "Войти", true) { openLogin() }
            .apply { isEnabled = repository.configured && !repository.busy.value })
        if (!repository.configured) panel.addView(text("Адреса API и Keycloak не настроены для этой сборки.", 14, muted))
        body.addView(panel)
    }

    private fun showPlan() {
        val local = repository.data.value
        val top = row().apply { gravity = Gravity.CENTER_VERTICAL }
        top.addView(text("Мои выезды", 29, ink, true), LinearLayout.LayoutParams(0, -2, 1f))
        top.addView(button("Обновить", false) { scope.launch { repository.sync(true) } }.apply { isEnabled = !repository.busy.value })
        body.addView(top)
        if (local.refreshedAt > 0) body.addView(text("Обновлено в ${localTime(Instant.ofEpochMilli(local.refreshedAt).toString())}", 13, muted))
        if (repository.busy.value) {
            body.addView(ProgressBar(this, null, android.R.attr.progressBarStyleHorizontal).apply { isIndeterminate = true }, LinearLayout.LayoutParams(-1, dp(4)))
        }
        space(body, 16)
        if (local.message != null || local.queue.isNotEmpty()) {
            val notice = card(Color.parseColor("#FFF8E6"))
            if (local.queue.isNotEmpty()) notice.addView(text("Ожидают отправки: ${local.queue.size}", 16, ink, true))
            local.message?.let { notice.addView(text(it, 14, ink)) }
            if (local.blocked) notice.addView(button("Войти снова", false) { openLogin() })
            body.addView(notice)
            space(body, 12)
        }
        val shifts = local.plan?.shifts.orEmpty()
        if (shifts.isEmpty()) {
            val panel = card()
            panel.addView(text(if (local.plan == null) "Загрузка плана" else "Выездов пока нет", 23, ink, true))
            space(panel, 8)
            panel.addView(text(if (local.plan == null) "Нажмите «Обновить», чтобы получить назначения с сервера." else "Диспетчер пока не назначил вам смену. Новые назначения появятся здесь.", 15, muted))
            body.addView(panel)
            return
        }
        val shift = shifts.firstOrNull { it.shift == selectedShift } ?: shifts.firstOrNull { it.status == "active" } ?: shifts.first()
        selectedShift = shift.shift
        if (shifts.size > 1) {
            body.addView(button("${localDate(shift.start)}  ▾", false) {
                AlertDialog.Builder(this).setTitle("Выберите смену")
                    .setItems(shifts.map { "${localDate(it.start)} · ${localTime(it.start)}–${localTime(it.end)} · ${statusLabel(it.status)}" }.toTypedArray()) { _, index ->
                        selectedShift = shifts[index].shift; render()
                    }.show()
            })
            space(body, 12)
        }
        val completed = shift.orders.count { it.status == "completed" }
        val summary = card(green)
        summary.addView(text("${localDate(shift.start)} · ${statusLabel(shift.status)}", 14, Color.WHITE))
        space(summary, 8)
        summary.addView(text("$completed из ${shift.orders.size}", 33, Color.WHITE, true))
        summary.addView(text("выездов завершено", 14, Color.WHITE))
        space(summary, 14)
        summary.addView(ProgressBar(this, null, android.R.attr.progressBarStyleHorizontal).apply {
            max = shift.orders.size.coerceAtLeast(1); progress = completed
            progressTintList = android.content.res.ColorStateList.valueOf(Color.WHITE)
            progressBackgroundTintList = android.content.res.ColorStateList.valueOf(Color.parseColor("#399280"))
        }, LinearLayout.LayoutParams(-1, dp(10)))
        space(summary, 12)
        summary.addView(text("${shift.branch}  ·  ${localTime(shift.start)}–${localTime(shift.end)}", 14, Color.WHITE))
        body.addView(summary)
        space(body, 20)
        showTracking(local)
        body.addView(text("Маршрут смены", 22, ink, true))
        space(body, 12)
        if (shift.orders.isEmpty()) body.addView(text("Список визитов пуст.", 15, muted))
        shift.orders.sortedBy { it.sequence }.forEach { visit ->
            showVisit(shift, visit, local)
            space(body, 12)
        }
    }

    private fun showTracking(local: LocalData) {
        local.trackingShift() ?: return
        val tracking = card(paleGreen)
        tracking.addView(text(if (repository.tracking.value) "Геолокация включена" else "Геолокация поездки", 16, green, true))
        val enabled = locationEnabled(this)
        tracking.addView(text(when {
            repository.tracking.value -> "Координаты передаются раз в минуту."
            !enabled -> "Геолокация выключена на устройстве."
            else -> "Разрешите доступ к местоположению для передачи координат диспетчеру."
        }, 14, ink))
        if (!repository.tracking.value) tracking.addView(button(if (enabled) "Включить геолокацию" else "Настройки геолокации", false) {
            if (!enabled) launchExternal(Intent(Settings.ACTION_LOCATION_SOURCE_SETTINGS))
            else if (hasLocationPermission(this)) {
                serviceRequested = false
                ensureTracking()
            } else requestPermissions(arrayOf(Manifest.permission.ACCESS_FINE_LOCATION, Manifest.permission.ACCESS_COARSE_LOCATION), LOCATION)
        })
        body.addView(tracking)
        space(body, 20)
    }

    private fun showVisit(shift: Shift, visit: Visit, local: LocalData) {
        val current = shift.currentVisit?.order == visit.order
        val panel = card(border = if (current) green else line)
        val top = row().apply { gravity = Gravity.CENTER_VERTICAL }
        top.addView(text("${visit.sequence.toString().padStart(2, '0')}  ·  ${localTime(visit.window)}–${localTime(visit.end)}", 14, muted, true), LinearLayout.LayoutParams(0, -2, 1f))
        top.addView(text(statusLabel(visit.status), 12, green, true).apply {
            background = rounded(paleGreen, 12); setPadding(dp(10), dp(7), dp(10), dp(7))
        })
        panel.addView(top)
        space(panel, 12)
        panel.addView(text(visit.service, 20, ink, true))
        space(panel, 5)
        panel.addView(text(visit.address, 16, ink))
        visit.name?.takeIf { it.isNotBlank() }?.let { panel.addView(text(it, 14, muted)) }
        visit.details?.description()?.takeIf { it.isNotBlank() }?.let { space(panel, 6); panel.addView(text(it, 14, muted)) }
        if (visit.travelSeconds > 0) { space(panel, 8); panel.addView(text("Время в пути ≈ ${(visit.travelSeconds + 59) / 60} мин", 13, muted)) }
        val next = nextStatus[visit.status]
        if (current && shift.status == "active" && next != null) {
            space(panel, 14)
            val actions = row()
            if (visit.point.size == 2) actions.addView(button("Маршрут", false) {
                val latitude = visit.point[1]; val longitude = visit.point[0]
                launchExternal(Intent(Intent.ACTION_VIEW, Uri.parse("geo:$latitude,$longitude?q=$latitude,$longitude")))
            }, LinearLayout.LayoutParams(0, dp(48), 1f))
            visit.contact?.takeIf { it.isNotBlank() }?.let { phone ->
                actions.addView(button("Позвонить", false) { launchExternal(Intent(Intent.ACTION_DIAL, Uri.fromParts("tel", phone, null))) }, LinearLayout.LayoutParams(0, dp(48), 1f))
            }
            panel.addView(actions)
            space(panel, 8)
            val pending = local.queue.any { it.visit?.order == visit.order }
            panel.addView(button(if (pending) "Ожидает отправки…" else actionLabel(next), true) {
                if (next == "completed") AlertDialog.Builder(this).setTitle("Завершить работу?")
                    .setMessage("Статус будет отправлен диспетчеру.")
                    .setNegativeButton("Отмена", null).setPositiveButton("Завершить") { _, _ -> sendStatus(shift, visit) }.show()
                else sendStatus(shift, visit)
            }.apply {
                isEnabled = !local.blocked && !local.refreshRequired && local.queue.none { it.visit != null } && shift.version > 0
            })
        }
        body.addView(panel)
    }

    private fun sendStatus(shift: Shift, visit: Visit) = scope.launch {
        if (repository.enqueueVisit(shift.shift, visit.order)) repository.sync(false)
        else toast("Обновите план и повторите действие")
    }

    private fun ensureTracking() {
        val needed = repository.signedIn.value && repository.data.value.trackingShift() != null
        if (!needed) {
            if (serviceRequested || repository.tracking.value) stopService(Intent(this, TrackingService::class.java))
            serviceRequested = false
            return
        }
        if (!resumed || serviceRequested || repository.tracking.value || !hasLocationPermission(this) || !locationEnabled(this)) return
        try {
            startForegroundService(Intent(this, TrackingService::class.java))
            serviceRequested = true
        } catch (_: RuntimeException) { toast("Не удалось включить геолокацию") }
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode == LOCATION && hasLocationPermission(this)) {
            ensureTracking()
            if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
                requestPermissions(arrayOf(Manifest.permission.POST_NOTIFICATIONS), NOTIFICATIONS)
            }
        }
        render()
    }

    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        super.onActivityResult(requestCode, resultCode, data)
        if (requestCode != LOGIN || data == null) return
        scope.launch {
            if (repository.login(data)) repository.sync(true)
            else toast(if (repository.signedIn.value) "Войдите с прежней учётной записью или выйдите из текущего аккаунта." else "Вход не выполнен. Попробуйте снова.")
        }
    }

    private fun openLogin() {
        try { startActivityForResult(repository.loginIntent(), LOGIN) }
        catch (_: Exception) { toast("Не удалось открыть браузер для входа") }
    }

    private fun confirmLogout() {
        val pending = repository.data.value.queue.size
        AlertDialog.Builder(this).setTitle("Выйти из аккаунта?")
            .setMessage(if (pending > 0) "Не отправлено событий: $pending. При выходе локальная очередь будет удалена." else "Потребуется повторный вход через Keycloak.")
            .setNegativeButton("Отмена", null).setPositiveButton(if (pending > 0) "Удалить очередь и выйти" else "Выйти") { _, _ ->
                scope.launch { repository.logout(); selectedShift = null; ensureTracking() }
            }.show()
    }

    private fun launchExternal(intent: Intent) {
        try { startActivity(intent) } catch (_: Exception) { toast("Нет приложения для этого действия") }
    }

    private fun toast(message: String) = Toast.makeText(this, message, Toast.LENGTH_LONG).show()
    private fun dp(value: Int) = (value * resources.displayMetrics.density + .5f).toInt()
    private fun column() = LinearLayout(this).apply { orientation = LinearLayout.VERTICAL }
    private fun row() = LinearLayout(this).apply { orientation = LinearLayout.HORIZONTAL }
    private fun space(parent: LinearLayout, height: Int) { parent.addView(View(this), LinearLayout.LayoutParams(1, dp(height))) }
    private fun text(value: String, size: Int, color: Int, bold: Boolean = false) = TextView(this).apply {
        text = value; textSize = size.toFloat(); setTextColor(color)
        if (bold) typeface = Typeface.create("sans-serif-medium", Typeface.NORMAL)
        setLineSpacing(dp(2).toFloat(), 1f)
    }
    private fun rounded(color: Int, radius: Int, border: Int? = null) = GradientDrawable().apply {
        setColor(color); cornerRadius = dp(radius).toFloat(); border?.let { setStroke(dp(1), it) }
    }
    private fun card(color: Int = Color.WHITE, border: Int? = null) = column().apply {
        background = rounded(color, 18, border); setPadding(dp(18), dp(18), dp(18), dp(18))
    }
    private fun button(label: String, primary: Boolean, action: () -> Unit) = Button(this).apply {
        text = label; isAllCaps = false; textSize = 14f; minHeight = dp(48)
        setPadding(dp(12), dp(8), dp(12), dp(8)); setTextColor(if (primary) Color.WHITE else green)
        background = rounded(if (primary) green else paleGreen, 12)
        setOnClickListener { action() }
    }
    companion object { private const val LOGIN = 10; private const val LOCATION = 11; private const val NOTIFICATIONS = 12 }
}
