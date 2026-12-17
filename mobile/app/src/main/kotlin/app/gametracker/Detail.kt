package app.gametracker

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.gametracker.api.models.Achievement
import app.gametracker.api.models.Game
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

sealed interface DetailState {
    data object Loading : DetailState
    data object Error : DetailState
    data object NotFound : DetailState
    data class Content(val unlocked: List<Achievement>, val locked: List<Achievement>) : DetailState
}

class DetailViewModel(
    val game: Game,
    private val backend: Backend,
    private val onUnauthorized: () -> Unit,
) : ViewModel() {
    private val _state = MutableStateFlow<DetailState>(DetailState.Loading)
    val state: StateFlow<DetailState> = _state

    init { load() }

    fun load() {
        _state.value = DetailState.Loading
        viewModelScope.launch {
            try {
                val (unlocked, locked) = splitAchievements(backend.achievements(game.id))
                _state.value = DetailState.Content(unlocked, locked)
            } catch (e: Unauthorized) {
                onUnauthorized()
            } catch (e: NotFound) {
                _state.value = DetailState.NotFound
            } catch (e: Exception) {
                _state.value = DetailState.Error
            }
        }
    }
}
