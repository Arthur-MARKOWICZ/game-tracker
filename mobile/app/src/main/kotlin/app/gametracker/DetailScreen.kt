package app.gametracker

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.unit.dp
import app.gametracker.api.models.Achievement
import app.gametracker.api.models.Game
import coil3.compose.AsyncImage
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun DetailScreen(vm: DetailViewModel, onBack: () -> Unit) {
    val s = vm.state.collectAsStateValue()
    Scaffold(topBar = {
        TopAppBar(title = { Text(vm.game.name, maxLines = 1) }, navigationIcon = { TextButton(onClick = onBack) { Text("‹ Voltar") } })
    }) { pad ->
        Column(Modifier.padding(pad)) {
            when (s) {
                DetailState.Loading -> Centered { CircularProgressIndicator() }
                DetailState.Error -> Message("Não foi possível carregar as conquistas.", "Tentar de novo", vm::load)
                DetailState.NotFound -> Message("Jogo não encontrado", "Voltar à biblioteca", onBack)
                is DetailState.Content -> Achievements(vm.game, s)
            }
        }
    }
}

@Composable
private fun Achievements(game: Game, s: DetailState.Content) {
    val empty = s.unlocked.isEmpty() && s.locked.isEmpty()
    LazyColumn(contentPadding = androidx.compose.foundation.layout.PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        item {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Cover(game, Modifier.fillMaxWidth())
                Text("${formatHours(game.hoursPlayed)} · ${formatPercent(if (empty) null else game.completionPercent)}", style = MaterialTheme.typography.titleMedium)
                if (!empty) {
                    GameProgress(game)
                    Text("${s.unlocked.size} de ${s.unlocked.size + s.locked.size} desbloqueadas", style = MaterialTheme.typography.bodySmall)
                } else Text("Este jogo não tem conquistas.")
            }
        }
        if (s.unlocked.isNotEmpty()) item { Text("Desbloqueadas", style = MaterialTheme.typography.titleSmall) }
        items(s.unlocked, key = { "u" + it.id }) { AchievementRow(it) }
        if (s.locked.isNotEmpty()) item { Text("Bloqueadas", style = MaterialTheme.typography.titleSmall) }
        items(s.locked, key = { "l" + it.id }) { AchievementRow(it) }
    }
}

@Composable
private fun AchievementRow(a: Achievement) {
    Row(Modifier.fillMaxWidth().alpha(if (a.unlocked) 1f else 0.55f), horizontalArrangement = Arrangement.spacedBy(12.dp), verticalAlignment = Alignment.CenterVertically) {
        AsyncImage(model = a.iconUrl?.toString(), contentDescription = null, modifier = Modifier.size(48.dp))
        Column(Modifier.weight(1f)) {
            Text(a.name, style = MaterialTheme.typography.bodyLarge)
            a.description?.let { Text(it, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant) }
            a.unlockedAt?.let { Text(it.atZoneSameInstant(ZoneId.systemDefault()).format(DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM)), style = MaterialTheme.typography.labelSmall) }
        }
        a.rarityPercent?.let { Text("${"%.1f".format(it)}%", style = MaterialTheme.typography.labelMedium) }
    }
}
