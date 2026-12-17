package app.gametracker

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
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
import androidx.compose.ui.draw.clip
import androidx.compose.ui.unit.dp
import app.gametracker.api.apis.GamesApi.FilterListGames
import app.gametracker.api.apis.GamesApi.SortListGames
import app.gametracker.api.models.Game
import coil3.compose.AsyncImage

@Composable
fun Cover(game: Game, modifier: Modifier = Modifier) =
    AsyncImage(model = game.imageUrl?.toString(), contentDescription = null, modifier = modifier.clip(RoundedCornerShape(6.dp)))

@Composable
fun GameProgress(game: Game) {
    val p = game.completionPercent
    if (p != null) LinearProgressIndicator(progress = { p / 100f }, modifier = Modifier.fillMaxWidth())
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun LibraryScreen(vm: LibraryViewModel, name: String, onLogout: () -> Unit, onFriends: () -> Unit, onOpen: (Game) -> Unit) {
    val s = vm.state.collectAsStateValue()
    var menu by remember { mutableStateOf(false) }
    Scaffold(topBar = {
        TopAppBar(title = { Text("Biblioteca · $name") }, actions = {
            TextButton(onClick = { menu = true }) { Text("Ordenar") }
            DropdownMenu(menu, { menu = false }) {
                listOf(SortListGames.NAME to "Nome", SortListGames.HOURS to "Horas", SortListGames.COMPLETION to "Conclusão").forEach { (k, label) ->
                    DropdownMenuItem(text = { Text(if (s.sort == k) "✓ $label" else label) }, onClick = { menu = false; vm.setSort(k) })
                }
            }
            TextButton(onClick = onFriends) { Text("Amigos") }
            TextButton(onClick = onLogout) { Text("Sair") }
        })
    }) { pad ->
        Column(Modifier.padding(pad).fillMaxSize()) {
            Row(Modifier.horizontalScroll(rememberScrollState()).padding(horizontal = 12.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                listOf<Pair<FilterListGames?, String>>(null to "Todos", FilterListGames.PLAYING to "Jogando agora", FilterListGames.COMPLETED to "100%").forEach { (f, label) ->
                    FilterChip(selected = s.filter == f, onClick = { vm.setFilter(f) }, label = { Text(label) })
                }
            }
            when {
                s.loading -> Centered { CircularProgressIndicator() }
                s.error -> Message("Não foi possível carregar os jogos.", "Tentar de novo", vm::load)
                s.games.isEmpty() -> Message("Nenhum jogo sincronizado ainda.")
                else -> LazyColumn(contentPadding = androidx.compose.foundation.layout.PaddingValues(12.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    items(s.games, key = { it.id }) { g -> GameRow(g) { onOpen(g) } }
                }
            }
        }
    }
}

@Composable
private fun GameRow(g: Game, onClick: () -> Unit) {
    Row(Modifier.fillMaxWidth().clickable(onClick = onClick), horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
        Cover(g, Modifier.size(width = 92.dp, height = 43.dp))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(g.name, maxLines = 1, style = MaterialTheme.typography.bodyLarge)
            GameProgress(g)
        }
        Column(horizontalAlignment = Alignment.End) {
            Text(formatPercent(g.completionPercent), style = MaterialTheme.typography.bodyMedium)
            Text(formatHours(g.hoursPlayed), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}
