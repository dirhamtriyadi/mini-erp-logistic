import java.net.URI

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}

// Store origins without trailing slash. Retrofit's slash is added internally.
fun apiOrigin(value: String): String {
    val origin = value.trim().removeSuffix("/")
    val uri = URI(origin)
    require(uri.scheme in listOf("http", "https") && !uri.host.isNullOrBlank() &&
        uri.rawUserInfo == null && uri.rawPath.isNullOrEmpty() &&
        uri.rawQuery == null && uri.rawFragment == null &&
        (uri.port == -1 || uri.port in 1..65535)) {
        "apiBaseUrl harus berupa origin HTTP(S), misalnya http://192.168.1.34:8081; tanpa /api/v1, query, atau credential."
    }
    return origin
}
val commonApiUrl = providers.gradleProperty("apiBaseUrl")
val debugApiOrigin = apiOrigin(providers.gradleProperty("debugApiBaseUrl").orElse(commonApiUrl).orElse("http://10.0.2.2:8080").get())
val releaseApiOrigin = apiOrigin(providers.gradleProperty("releaseApiBaseUrl").orElse(commonApiUrl).orElse("https://logistics.example.com").get())
val validateReleaseApiOrigin = tasks.register("validateReleaseApiOrigin") {
    doLast {
        require(releaseApiOrigin.startsWith("https://")) {
            "Release memerlukan base URL HTTPS. Gunakan assembleDebug untuk backend HTTP di jaringan lokal."
        }
    }
}
tasks.matching { it.name == "preReleaseBuild" }.configureEach { dependsOn(validateReleaseApiOrigin) }

android {
    namespace = "id.minierp.mobile"
    compileSdk = 36
    buildToolsVersion = "36.0.0"
    defaultConfig {
        applicationId = "id.minierp.mobile"
        minSdk = 26
        targetSdk = 36
        versionCode = 5
        versionName = "0.2.3"
    }
    buildTypes {
        debug {
            applicationIdSuffix = ".debug"
            buildConfigField("String", "API_BASE_URL", "\"${debugApiOrigin}\"")
        }
        release {
            isMinifyEnabled = true
            proguardFiles(
                getDefaultProguardFile("proguard-android-optimize.txt"),
                "proguard-rules.pro",
            )
            buildConfigField("String", "API_BASE_URL", "\"${releaseApiOrigin}\"")
        }
    }
    buildFeatures {
        compose = true
        buildConfig = true
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
}

dependencies {
    implementation(platform("androidx.compose:compose-bom:2025.10.01"))
    implementation("androidx.activity:activity-compose:1.11.0")
    implementation("androidx.compose.material3:material3")
    implementation("androidx.compose.material:material-icons-extended")
    implementation("androidx.compose.ui:ui-tooling-preview")
    debugImplementation("androidx.compose.ui:ui-tooling")
    implementation("androidx.lifecycle:lifecycle-viewmodel-compose:2.9.4")
    implementation("androidx.lifecycle:lifecycle-runtime-compose:2.9.4")
    implementation("com.squareup.retrofit2:retrofit:2.11.0")
    implementation("com.squareup.retrofit2:converter-gson:2.11.0")
    implementation("com.squareup.okhttp3:okhttp:4.12.0")
    implementation("com.google.android.gms:play-services-code-scanner:16.1.0")
    implementation("com.google.zxing:core:3.5.3")
    testImplementation("junit:junit:4.13.2")
}

kotlin { compilerOptions { jvmTarget.set(org.jetbrains.kotlin.gradle.dsl.JvmTarget.JVM_17) } }
