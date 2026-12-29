plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
}

fun quoted(value: String) = "\"${value.replace("\\", "\\\\").replace("\"", "\\\"")}\""

android {
    namespace = "ru.sla.engineer"
    compileSdk = 35
    buildToolsVersion = "35.0.0"

    defaultConfig {
        applicationId = "ru.sla.engineer"
        minSdk = 26
        targetSdk = 35
        versionCode = 3
        versionName = "1.2.0"
        manifestPlaceholders["appAuthRedirectScheme"] = "ru.sla.engineer"
    }

    buildTypes {
        debug {
            buildConfigField("String", "API_BASE_URL", quoted("http://127.0.0.1:8100/v1/"))
            buildConfigField("String", "OIDC_ISSUER", quoted("http://127.0.0.1:8105/realms/sla"))
        }
        release {
            buildConfigField("String", "API_BASE_URL", quoted(providers.gradleProperty("slaApiUrl").orElse("").get()))
            buildConfigField("String", "OIDC_ISSUER", quoted(providers.gradleProperty("slaIssuer").orElse("").get()))
        }
    }

    buildFeatures { buildConfig = true }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    kotlinOptions { jvmTarget = "17" }
}

dependencies {
    implementation("net.openid:appauth:0.11.1")
    implementation("com.squareup.retrofit2:retrofit:2.11.0")
    implementation("com.squareup.retrofit2:converter-gson:2.11.0")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.8.1")
    implementation("androidx.work:work-runtime-ktx:2.9.1")
    implementation("org.maplibre.gl:android-sdk:11.8.0")
    testImplementation("junit:junit:4.13.2")
}
