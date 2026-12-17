package app.gametracker

import android.annotation.SuppressLint
import android.graphics.Bitmap
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.material3.Button
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.viewinterop.AndroidView
import java.net.URI

@Composable
fun LoginScreen(apiUrl: String, message: String?, onDone: () -> Unit) {
    var web by remember { mutableStateOf(false) }
    if (web) {
        BackHandler { web = false }
        LoginWebView(apiUrl, Modifier.fillMaxSize().safeDrawingPadding()) { web = false; onDone() }
    } else {
        Message(message ?: "Game Tracker", "Entrar com Steam") { web = true }
    }
}

@SuppressLint("SetJavaScriptEnabled") // a página de login da Steam exige JS
@Composable
private fun LoginWebView(apiUrl: String, modifier: Modifier, onDone: () -> Unit) {
    val host = URI(apiUrl).host
    AndroidView(modifier = modifier, onRelease = { it.destroy() }, factory = { ctx ->
        WebView(ctx).apply {
            settings.javaScriptEnabled = true
            webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(view: WebView, request: WebResourceRequest): Boolean {
                    if (!request.isForMainFrame || !isLoginDone(request.url.toString(), host)) return false
                    onDone()
                    return true
                }
            }
            loadUrl("$apiUrl/auth/steam/login")
        }
    })
}
