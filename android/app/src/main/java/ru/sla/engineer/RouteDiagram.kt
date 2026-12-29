package ru.sla.engineer

import android.content.Context
import android.graphics.Canvas
import android.graphics.Color
import android.graphics.Paint
import android.graphics.Path
import android.view.View
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.min

/** Draws the GeoJSON route returned by the SLA server, preserving its geographic aspect ratio. */
class RouteDiagram(context: Context, private val route: RoutePath) : View(context) {
    private val paint = Paint(Paint.ANTI_ALIAS_FLAG)
    private val density = resources.displayMetrics.density

    init {
        contentDescription = "Схема рассчитанного маршрута от начальной точки до места визита"
    }

    override fun onDraw(canvas: Canvas) {
        super.onDraw(canvas)
        val coordinates = route.geometry.coordinates
        val latitude = coordinates.map { it[1] }.average()
        val longitudeScale = cos(latitude * PI / 180.0).coerceAtLeast(0.01)
        val xs = coordinates.map { it[0] * longitudeScale }
        val ys = coordinates.map { -it[1] }
        val minX = xs.minOrNull() ?: return
        val maxX = xs.maxOrNull() ?: return
        val minY = ys.minOrNull() ?: return
        val maxY = ys.maxOrNull() ?: return
        val padding = 28 * density
        val availableWidth = (width - 2 * padding).coerceAtLeast(1f)
        val availableHeight = (height - 2 * padding).coerceAtLeast(1f)
        val scale = min(availableWidth / (maxX - minX).coerceAtLeast(1e-8), availableHeight / (maxY - minY).coerceAtLeast(1e-8))
        val offsetX = (width - (maxX - minX) * scale) / 2
        val offsetY = (height - (maxY - minY) * scale) / 2
        val points = xs.indices.map { i -> ((xs[i] - minX) * scale + offsetX).toFloat() to ((ys[i] - minY) * scale + offsetY).toFloat() }

        canvas.drawColor(Color.parseColor("#E6F4EE"))
        val path = Path().apply {
            moveTo(points.first().first, points.first().second)
            points.drop(1).forEach { lineTo(it.first, it.second) }
        }
        paint.style = Paint.Style.STROKE
        paint.strokeCap = Paint.Cap.ROUND
        paint.strokeJoin = Paint.Join.ROUND
        paint.color = Color.WHITE
        paint.strokeWidth = 8 * density
        canvas.drawPath(path, paint)
        paint.color = Color.parseColor("#006954")
        paint.strokeWidth = 4 * density
        canvas.drawPath(path, paint)
        paint.style = Paint.Style.FILL
        paint.textSize = 12 * density
        paint.textAlign = Paint.Align.CENTER
        for ((point, label) in listOf(points.first() to "А", points.last() to "Б")) {
            paint.color = Color.parseColor("#142E40")
            canvas.drawCircle(point.first, point.second, 12 * density, paint)
            paint.color = Color.WHITE
            canvas.drawText(label, point.first, point.second - (paint.ascent() + paint.descent()) / 2, paint)
        }
    }
}
