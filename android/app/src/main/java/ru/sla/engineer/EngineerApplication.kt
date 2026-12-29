package ru.sla.engineer

import android.app.Application

class EngineerApplication : Application() {
    val repository by lazy { EngineerRepository(this) }
}
