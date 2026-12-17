plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
    alias(libs.plugins.openapi.generator)
}

val apiUrl = providers.gradleProperty("apiUrl").get()
val genDir = layout.buildDirectory.dir("generated/openapi")

// Cliente e modelos saem de docs/openapi.yaml em build; nada gerado vai para o git.
openApiGenerate {
    generatorName.set("kotlin")
    inputSpec.set(rootProject.file("../docs/openapi.yaml").absolutePath)
    outputDir.set(genDir.get().asFile.absolutePath)
    packageName.set("app.gametracker.api")
    apiPackage.set("app.gametracker.api.apis")
    modelPackage.set("app.gametracker.api.models")
    library.set("jvm-okhttp4")
    globalProperties.set(mapOf("apis" to "", "models" to "", "supportingFiles" to ""))
    configOptions.set(mapOf("serializationLibrary" to "kotlinx_serialization", "useCoroutines" to "true", "omitGradleWrapper" to "true", "enumPropertyNaming" to "UPPERCASE"))
}

// shortcut: o gerador emite um `reified T` inferido como interseção, que o Kotlin 2.5 rejeita; remendo no texto gerado, remover quando o gerador corrigir.
tasks.named("openApiGenerate") {
    doLast {
        val f = genDir.get().file("src/main/kotlin/app/gametracker/api/infrastructure/ApiClient.kt").asFile
        f.writeText(f.readText().replace("parseDateToQueryString(value)", "parseDateToQueryString<Any>(value)"))
    }
}

android {
    namespace = "app.gametracker"
    compileSdk { version = release(37) { minorApiLevel = 1 } }

    defaultConfig {
        applicationId = "app.gametracker"
        minSdk = 26
        targetSdk = 37
        versionCode = 1
        versionName = "0.1"
        buildConfigField("String", "API_URL", "\"${apiUrl.trimEnd('/')}\"")
    }
    buildFeatures {
        compose = true
        buildConfig = true
    }
    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }
    sourceSets["main"].kotlin.directories.add("build/generated/openapi/src/main/kotlin")
}

tasks.matching { it.name.startsWith("compile") && it.name.contains("Kotlin") }.configureEach {
    dependsOn("openApiGenerate")
}

dependencies {
    implementation(platform(libs.compose.bom))
    implementation(libs.compose.ui)
    implementation(libs.compose.material3)
    implementation(libs.activity.compose)
    implementation(libs.lifecycle.viewmodel.compose)
    implementation(libs.lifecycle.runtime.compose)
    implementation(libs.nav3.runtime)
    implementation(libs.nav3.ui)
    implementation(libs.okhttp)
    implementation(libs.coil.compose)
    implementation(libs.coil.network.okhttp)
    implementation(libs.serialization.json)
    implementation(libs.coroutines.android)
    testImplementation(libs.junit)
    testImplementation(libs.coroutines.test)
}
