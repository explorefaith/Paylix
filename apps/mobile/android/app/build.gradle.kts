import java.util.Properties

plugins {
    id("com.android.application")
    id("org.jetbrains.kotlin.android")
    id("org.jetbrains.kotlin.plugin.compose")
}

val keystoreProperties = Properties()
val keystorePropertiesFile = rootProject.file("key.properties")
if (keystorePropertiesFile.exists()) {
    keystoreProperties.load(keystorePropertiesFile.inputStream())
}

android {
    namespace = "bd.paylix.app"
    compileSdk = 35
    ndkVersion = "27.0.12077973"

    defaultConfig {
        applicationId = "bd.paylix.app"
        minSdk = 24
        targetSdk = 35
        versionCode = 7
        versionName = "0.4.0"
    }

    signingConfigs {
        create("release") {
            if (keystorePropertiesFile.exists()) {
                storeFile = file(keystoreProperties["storeFile"] as String)
                storePassword = keystoreProperties["storePassword"] as String
                keyAlias = keystoreProperties["keyAlias"] as String
                keyPassword = keystoreProperties["keyPassword"] as String
            }
        }
    }

    buildTypes {
        release {
            // Only attach the config when a keystore exists. With no key the
            // release packaging tasks are still created, and the check below
            // stops the build before they can produce an unsigned APK.
            if (keystorePropertiesFile.exists()) {
                signingConfig = signingConfigs.getByName("release")
            }
            // Debuggable is off by default for release; pinned so a future change
            // to the defaults cannot quietly turn it on in a shipped build.
            isDebuggable = false
            isMinifyEnabled = false
            isShrinkResources = false
        }
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    kotlinOptions {
        jvmTarget = "17"
    }

    buildFeatures {
        compose = true
    }

    packaging {
        resources {
            excludes += "/META-INF/{AL2.0,LGPL2.1}"
        }
    }
}

// Fail closed, but only when a release artifact is actually being built. A
// release build with no keystore used to fall back to the debug key, which
// produces an APK that can never be updated over a properly signed one — and
// nothing in a directory listing shows it. The check is a dependency of the
// release packaging tasks, not configuration of every build, so `assembleDebug`
// on a machine with no release key still works.
val checkReleaseKeystore by tasks.registering {
    doFirst {
        if (!keystorePropertiesFile.exists()) {
            throw GradleException(
                "apps/mobile/android/key.properties is missing. A release build needs a real " +
                    "keystore: copy key.properties.example, point storeFile at your .jks, and " +
                    "keep both outside version control. See docs/setup.md.",
            )
        }
    }
}
tasks.matching {
    it.name == "packageRelease" || it.name == "packageReleaseBundle" || it.name == "signReleaseBundle"
}.configureEach {
    dependsOn(checkReleaseKeystore)
}

dependencies {
    implementation("androidx.core:core-ktx:1.13.1")
    // FragmentActivity (needed by androidx.biometric) plus the Theme.AppCompat
    // parent used by LaunchTheme/NormalTheme.
    implementation("androidx.appcompat:appcompat:1.6.1")
    implementation("androidx.activity:activity-compose:1.9.3")
    implementation("androidx.compose.ui:ui:1.7.5")
    implementation("androidx.compose.ui:ui-graphics:1.7.5")
    implementation("androidx.compose.ui:ui-tooling-preview:1.7.5")
    implementation("androidx.compose.material3:material3:1.3.1")
    implementation("androidx.compose.material:material-icons-extended:1.7.5")
    implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.8.6")
    implementation("org.jetbrains.kotlinx:kotlinx-coroutines-android:1.8.1")
    implementation("androidx.biometric:biometric-ktx:1.2.0-alpha05")
    implementation("androidx.camera:camera-camera2:1.4.1")
    implementation("androidx.camera:camera-lifecycle:1.4.1")
    implementation("androidx.camera:camera-view:1.4.1")
    implementation("com.google.mlkit:barcode-scanning:17.2.0")
    debugImplementation("androidx.compose.ui:ui-tooling:1.7.5")
}
