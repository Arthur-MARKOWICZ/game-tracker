package app.gametracker

import app.gametracker.api.infrastructure.ClientException
import app.gametracker.api.models.Achievement
import java.time.OffsetDateTime
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class LogicTest {
    @Test fun `401 e 404 viram tipos proprios`() {
        assertTrue(mapError(ClientException(statusCode = 401)) is Unauthorized)
        assertTrue(mapError(ClientException(statusCode = 404)) is NotFound)
        val other = ClientException(statusCode = 400)
        assertEquals(other, mapError(other))
    }

    @Test fun `formata horas e percentual como o web`() {
        assertEquals("<1 h", formatHours(0.4f))
        assertEquals("0 h", formatHours(0f))
        assertEquals("1.235 h", formatHours(1234.6f))
        assertEquals("—", formatPercent(null))
        assertEquals("99%", formatPercent(99.9f))
    }

    private fun ach(id: String, unlocked: Boolean, at: String? = null, rarity: Float? = null) =
        Achievement(id = id, name = id, unlocked = unlocked, unlockedAt = at?.let(OffsetDateTime::parse), rarityPercent = rarity)

    @Test fun `separa e ordena conquistas`() {
        val (unlocked, locked) = splitAchievements(listOf(
            ach("u1", true, "2026-01-01T00:00:00Z"), ach("u2", true, "2026-03-01T00:00:00Z"), ach("u3", true),
            ach("l1", false, rarity = 5f), ach("l2", false, rarity = 40f), ach("l3", false),
        ))
        assertEquals(listOf("u2", "u1", "u3"), unlocked.map { it.id })
        assertEquals(listOf("l2", "l1", "l3"), locked.map { it.id })
        assertEquals(emptyList<Achievement>() to emptyList<Achievement>(), splitAchievements(emptyList()))
    }

    @Test fun `fim do login so no redirect para fora da Steam e de auth`() {
        val api = "10.0.2.2"
        assertFalse(isLoginDone("http://10.0.2.2:8080/auth/steam/login", api))
        assertFalse(isLoginDone("https://steamcommunity.com/openid/login?x=1", api))
        assertFalse(isLoginDone("https://store.steampowered.com/login", api))
        assertFalse(isLoginDone("http://10.0.2.2:8080/auth/steam/callback?openid.mode=id_res", api))
        assertTrue(isLoginDone("http://10.0.2.2:8080/", api))
        assertTrue(isLoginDone("https://app.example.com/", api))
        assertFalse(isLoginDone("about:blank", api))
    }
}
