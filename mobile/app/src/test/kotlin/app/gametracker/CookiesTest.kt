package app.gametracker

import okhttp3.Cookie
import okhttp3.HttpUrl.Companion.toHttpUrl
import org.junit.Assert.assertEquals
import org.junit.Test

class CookiesTest {
    private class MapStore : CookieStore {
        val jar = mutableMapOf<String, String>()
        override fun get(url: String) = jar.values.takeIf { it.isNotEmpty() }?.joinToString("; ")
        override fun set(url: String, setCookie: String) { jar[setCookie.substringBefore("=")] = setCookie.substringBefore(";") }
        override fun clear() = jar.clear()
    }

    private val url = "http://10.0.2.2:8080/me".toHttpUrl()

    @Test fun `guarda e devolve o cookie de sessao`() {
        val jar = StoreCookieJar(MapStore())
        jar.saveFromResponse(url, listOf(Cookie.Builder().name("session").value("abc").domain("10.0.2.2").build()))
        assertEquals(listOf("session=abc"), jar.loadForRequest(url).map { "${it.name}=${it.value}" })
    }

    @Test fun `sem cookie devolve lista vazia`() {
        assertEquals(emptyList<Cookie>(), StoreCookieJar(MapStore()).loadForRequest(url))
    }
}
