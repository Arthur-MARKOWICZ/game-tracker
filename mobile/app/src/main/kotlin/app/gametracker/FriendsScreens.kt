package app.gametracker

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.Button
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.unit.dp
import app.gametracker.api.models.AchievementComparison
import app.gametracker.api.models.AchievementSide
import app.gametracker.api.models.Friend
import app.gametracker.api.models.SharedGame
import coil3.compose.AsyncImage
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun Page(title: String, onBack: () -> Unit, content: @Composable () -> Unit) =
    Scaffold(topBar = {
        TopAppBar(title = { Text(title, maxLines = 1) }, navigationIcon = { TextButton(onClick = onBack) { Text("‹ Voltar") } })
    }) { pad -> Column(Modifier.padding(pad)) { content() } }

@Composable
fun FriendsScreen(vm: FriendsViewModel, onBack: () -> Unit, onOpen: (Friend) -> Unit) {
    val s = vm.state.collectAsStateValue()
    var steamId by remember { mutableStateOf("") }
    Page("Amigos", onBack) {
        LazyColumn(contentPadding = PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
            item {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedTextField(steamId, { steamId = it }, label = { Text("SteamID do amigo") }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    Text("Ao ser aceito, seu amigo passa a ver seus jogos, horas e conquistas.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    s.sendError?.let { Text(it, color = MaterialTheme.colorScheme.error) }
                    Button(onClick = { vm.send(steamId) { steamId = "" } }) { Text("Enviar pedido") }
                }
            }
            when {
                s.loading -> item { Centered { CircularProgressIndicator() } }
                s.error -> item { Message("Não foi possível carregar seus amigos.", "Tentar de novo", vm::load) }
                else -> {
                    section("Pedidos recebidos", s.incoming) { f -> Row { TextButton({ vm.accept(f.id) }) { Text("Aceitar") }; TextButton({ vm.remove(f.id) }) { Text("Recusar") } } }
                    section("Pedidos enviados", s.outgoing) { f -> TextButton({ vm.remove(f.id) }) { Text("Cancelar") } }
                    item { Text("Amigos (${s.friends.size})", style = MaterialTheme.typography.titleSmall) }
                    if (s.friends.isEmpty()) item { Text("Você ainda não tem amigos. Envie um pedido com o SteamID de quem já usa o game-tracker.") }
                    items(s.friends, key = { "f" + it.id }) { f ->
                        PersonRow(f, Modifier.clickable { onOpen(f) }) { TextButton({ vm.remove(f.id) }) { Text("Remover") } }
                    }
                }
            }
        }
    }
}

private fun androidx.compose.foundation.lazy.LazyListScope.section(title: String, list: List<Friend>, actions: @Composable (Friend) -> Unit) {
    if (list.isEmpty()) return
    item { Text("$title (${list.size})", style = MaterialTheme.typography.titleSmall) }
    items(list, key = { title + it.id }) { PersonRow(it, Modifier, actions) }
}

@Composable
private fun PersonRow(f: Friend, modifier: Modifier, actions: @Composable (Friend) -> Unit) =
    Row(modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        AsyncImage(model = f.avatarUrl?.toString(), contentDescription = null, modifier = Modifier.size(40.dp))
        Text(f.displayName, Modifier.weight(1f), style = MaterialTheme.typography.bodyLarge)
        actions(f)
    }

@Composable
fun FriendScreen(friend: Friend, vm: FriendViewModel, onBack: () -> Unit, onCompare: (SharedGame) -> Unit) {
    val s = vm.state.collectAsStateValue()
    Page(friend.displayName, onBack) {
        when (s) {
            FriendState.Loading -> Centered { CircularProgressIndicator() }
            FriendState.Error -> Message("Não foi possível carregar os jogos do amigo.", "Tentar de novo", vm::load)
            FriendState.NotFound -> Message("Amigo não encontrado", "Voltar aos amigos", onBack)
            is FriendState.Content -> LazyColumn(contentPadding = PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                item { Text("Jogos em comum (${s.shared.size})", style = MaterialTheme.typography.titleSmall) }
                if (s.shared.isEmpty()) item { Text("Vocês não têm jogos em comum.") }
                items(s.shared, key = { "s" + it.gameId }) { g ->
                    Column(Modifier.fillMaxWidth().clickable { onCompare(g) }) {
                        Text(g.name, style = MaterialTheme.typography.bodyLarge)
                        Text("Você: ${formatHours(g.mine.hoursPlayed)} · ${formatPercent(g.mine.completionPercent)}", style = MaterialTheme.typography.bodySmall)
                        Text("Amigo: ${formatHours(g.theirs.hoursPlayed)} · ${formatPercent(g.theirs.completionPercent)}", style = MaterialTheme.typography.bodySmall)
                    }
                }
                item { Text("Todos os jogos (${s.games.size})", style = MaterialTheme.typography.titleSmall) }
                if (s.games.isEmpty()) item { Text("Seu amigo ainda não tem jogos sincronizados.") }
                items(s.games, key = { "g" + it.id }) { g ->
                    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
                        Text(g.name, Modifier.weight(1f), maxLines = 1)
                        Text("${formatHours(g.hoursPlayed)} · ${formatPercent(g.completionPercent)}", style = MaterialTheme.typography.bodySmall)
                    }
                }
            }
        }
    }
}

@Composable
fun CompareScreen(gameName: String, vm: CompareViewModel, onBack: () -> Unit) {
    val s = vm.state.collectAsStateValue()
    Page(gameName, onBack) {
        when (s) {
            CompareState.Loading -> Centered { CircularProgressIndicator() }
            CompareState.Error -> Message("Não foi possível carregar a comparação.", "Tentar de novo", vm::load)
            CompareState.NotFound -> Message("Comparação não encontrada", "Voltar", onBack)
            is CompareState.Content -> LazyColumn(contentPadding = PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                item { Text("Você: ${s.mine} · Amigo: ${s.theirs} · Total: ${s.rows.size}", style = MaterialTheme.typography.titleMedium) }
                if (s.rows.isEmpty()) item { Text("Este jogo não tem conquistas.") }
                items(s.rows, key = { it.id }) { CompareRow(it) }
            }
        }
    }
}

private fun side(label: String, s: AchievementSide): String {
    val date = s.unlockedAt?.let { " em " + it.atZoneSameInstant(ZoneId.systemDefault()).format(DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM)) }.orEmpty()
    return "$label: " + if (s.unlocked) "✓ desbloqueada$date" else "✗ bloqueada"
}

@Composable
private fun CompareRow(a: AchievementComparison) =
    Row(Modifier.fillMaxWidth().alpha(if (a.mine.unlocked || a.theirs.unlocked) 1f else 0.55f), horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
        AsyncImage(model = a.iconUrl?.toString(), contentDescription = null, modifier = Modifier.size(48.dp))
        Column(Modifier.weight(1f)) {
            Text(a.name, style = MaterialTheme.typography.bodyLarge)
            (a.description ?: if (a.hidden) "Conquista oculta" else null)?.let { Text(it, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant) }
            Text(side("Você", a.mine), style = MaterialTheme.typography.labelSmall)
            Text(side("Amigo", a.theirs), style = MaterialTheme.typography.labelSmall)
        }
    }
