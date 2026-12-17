package app.gametracker

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.gametracker.api.apis.GamesApi.FilterListGames
import app.gametracker.api.apis.GamesApi.OrderListGames
import app.gametracker.api.apis.GamesApi.SortListGames
import app.gametracker.api.models.Game
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

data class LibraryState(
    val filter: FilterListGames? = null,
    val sort: SortListGames = SortListGames.NAME,
    val loading: Boolean = true,
    val error: Boolean = false,
    val games: List<Game> = emptyList(),
)

class LibraryViewModel(private val backend: Backend, private val onUnauthorized: () -> Unit) : ViewModel() {
    private val _state = MutableStateFlow(LibraryState())
    val state: StateFlow<LibraryState> = _state

    private var job: Job? = null

    init { load() }

    fun setFilter(f: FilterListGames?) { _state.value = _state.value.copy(filter = f); load() }
    fun setSort(s: SortListGames) { _state.value = _state.value.copy(sort = s); load() }

    fun load() {
        val s = _state.value.copy(loading = true, error = false)
        _state.value = s
        job?.cancel()
        job = viewModelScope.launch {
            // Nome sobe (A–Z); horas e conclusão descem (maiores primeiro).
            val order = if (s.sort == SortListGames.NAME) OrderListGames.ASC else OrderListGames.DESC
            try {
                val games = backend.games(s.filter, s.sort, order)
                _state.value = _state.value.copy(loading = false, games = games)
            } catch (e: Unauthorized) {
                onUnauthorized()
            } catch (e: Exception) {
                _state.value = _state.value.copy(loading = false, error = true)
            }
        }
    }
}
