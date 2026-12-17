package app.gametracker

import android.webkit.CookieManager
import okhttp3.Cookie
import okhttp3.CookieJar
import okhttp3.HttpUrl

interface CookieStore {
    fun get(url: String): String? // cabeçalho "a=b; c=d"
    fun set(url: String, setCookie: String)
    fun clear()
}

// O mesmo CookieManager que a WebView usa no login: o cookie `session` vale para a API e persiste em disco.
class WebViewCookieStore : CookieStore {
    private val m get() = CookieManager.getInstance()
    override fun get(url: String): String? = m.getCookie(url)
    override fun set(url: String, setCookie: String) { m.setCookie(url, setCookie); m.flush() }
    override fun clear() { m.removeAllCookies(null); m.flush() }
}

class StoreCookieJar(private val store: CookieStore) : CookieJar {
    override fun saveFromResponse(url: HttpUrl, cookies: List<Cookie>) =
        cookies.forEach { store.set(url.toString(), it.toString()) }

    override fun loadForRequest(url: HttpUrl): List<Cookie> =
        store.get(url.toString()).orEmpty().split(";").mapNotNull { Cookie.parse(url, it.trim()) }
}
