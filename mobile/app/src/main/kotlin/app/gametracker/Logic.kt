package app.gametracker

import app.gametracker.api.infrastructure.ClientException
import app.gametracker.api.models.Achievement
import java.net.URI
import java.util.Locale

class Unauthorized : Exception("sessão inválida")
class NotFound : Exception("não encontrado")

// 401 e 404 viram tipos próprios; o resto (rede, 5xx) segue como veio.
fun mapError(e: Throwable): Throwable = when {
    e is ClientException && e.statusCode == 401 -> Unauthorized()
    e is ClientException && e.statusCode == 404 -> NotFound()
    else -> e
}

// Mesmo formato do web: abaixo de 1 h não arredonda para "0 h".
fun formatHours(h: Float): String =
    if (h > 0 && h < 1) "<1 h" else String.format(Locale.forLanguageTag("pt-BR"), "%,d h", Math.round(h))

fun formatPercent(p: Float?): String = if (p == null) "—" else "${p.toInt()}%"

private fun time(a: Achievement) = a.unlockedAt?.toInstant()?.toEpochMilli() ?: 0L

// Desbloqueadas: mais recentes primeiro. Bloqueadas: mais comuns (fáceis) primeiro.
fun splitAchievements(list: List<Achievement>): Pair<List<Achievement>, List<Achievement>> =
    list.filter { it.unlocked }.sortedByDescending(::time) to
        list.filter { !it.unlocked }.sortedByDescending { it.rarityPercent ?: -1f }

// O login termina quando a WebView tenta sair da Steam e dos caminhos /auth/ da API:
// é o redirect do callback para APP_URL, que o app cancela em vez de carregar.
fun isLoginDone(url: String, apiHost: String): Boolean {
    val u = runCatching { URI(url) }.getOrNull() ?: return false
    val host = u.host ?: return false
    if (host.endsWith("steamcommunity.com") || host.endsWith("steampowered.com")) return false
    return !(host == apiHost && u.path.orEmpty().startsWith("/auth/"))
}

// Mensagem do envio de pedido: 404 já vem como NotFound; 400 e 409 chegam como ClientException.
fun sendErrorMessage(e: Throwable): String = when {
    e is NotFound -> "Usuário não encontrado: a pessoa precisa já ter entrado no game-tracker."
    e is ClientException && e.statusCode == 409 -> "Já existe um pedido ou uma amizade com esse usuário."
    e is ClientException && e.statusCode == 400 -> "Informe um SteamID válido que não seja o seu."
    else -> "Não foi possível enviar o pedido."
}
