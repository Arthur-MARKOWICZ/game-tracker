package app.gametracker

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.gametracker.api.models.AchievementComparison
import app.gametracker.api.models.Friend
import app.gametracker.api.models.Game
import app.gametracker.api.models.SharedGame
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

data class FriendsState(
    val loading: Boolean = true,
    val error: Boolean = false,
    val friends: List<Friend> = emptyList(),
    val incoming: List<Friend> = emptyList(),
    val outgoing: List<Friend> = emptyList(),
    val sendError: String? = null,
)

class FriendsViewModel(private val backend: Backend, private val onUnauthorized: () -> Unit) : ViewModel() {
    private val _state = MutableStateFlow(FriendsState())
    val state: StateFlow<FriendsState> = _state

    init { load() }

    fun load() {
        _state.value = _state.value.copy(loading = true, error = false)
        viewModelScope.launch {
            try {
                val (friends, reqs) = coroutineScope {
                    val f = async { backend.friends() }
                    val r = async { backend.friendRequests() }
                    f.await() to r.await()
                }
                _state.value = _state.value.copy(loading = false, friends = friends, incoming = reqs.incoming, outgoing = reqs.outgoing)
            } catch (e: Unauthorized) {
                onUnauthorized()
            } catch (e: Exception) {
                _state.value = _state.value.copy(loading = false, error = true)
            }
        }
    }

    fun send(steamId: String, onSent: () -> Unit = {}) {
        val id = steamId.trim()
        if (id.isEmpty()) return
        viewModelScope.launch {
            try {
                backend.sendFriendRequest(id)
                _state.value = _state.value.copy(sendError = null)
                onSent()
                load()
            } catch (e: Unauthorized) {
                onUnauthorized()
            } catch (e: Exception) {
                _state.value = _state.value.copy(sendError = sendErrorMessage(e))
            }
        }
    }

    fun accept(userId: String) = change { backend.acceptFriend(userId) }
    fun remove(userId: String) = change { backend.removeFriend(userId) }

    private fun change(op: suspend () -> Unit) {
        viewModelScope.launch {
            try { op(); load() } catch (e: Unauthorized) { onUnauthorized() } catch (e: Exception) { load() }
        }
    }
}

sealed interface FriendState {
    data object Loading : FriendState
    data object Error : FriendState
    data object NotFound : FriendState
    data class Content(val shared: List<SharedGame>, val games: List<Game>) : FriendState
}

class FriendViewModel(private val friendId: String, private val backend: Backend, private val onUnauthorized: () -> Unit) : ViewModel() {
    private val _state = MutableStateFlow<FriendState>(FriendState.Loading)
    val state: StateFlow<FriendState> = _state

    init { load() }

    fun load() {
        _state.value = FriendState.Loading
        viewModelScope.launch {
            try {
                _state.value = coroutineScope {
                    val s = async { backend.sharedGames(friendId) }
                    val g = async { backend.friendGames(friendId) }
                    FriendState.Content(s.await(), g.await())
                }
            } catch (e: Unauthorized) {
                onUnauthorized()
            } catch (e: NotFound) {
                _state.value = FriendState.NotFound
            } catch (e: Exception) {
                _state.value = FriendState.Error
            }
        }
    }
}

sealed interface CompareState {
    data object Loading : CompareState
    data object Error : CompareState
    data object NotFound : CompareState
    data class Content(val rows: List<AchievementComparison>) : CompareState {
        val mine get() = rows.count { it.mine.unlocked }
        val theirs get() = rows.count { it.theirs.unlocked }
    }
}

class CompareViewModel(
    private val friendId: String,
    private val gameId: String,
    private val backend: Backend,
    private val onUnauthorized: () -> Unit,
) : ViewModel() {
    private val _state = MutableStateFlow<CompareState>(CompareState.Loading)
    val state: StateFlow<CompareState> = _state

    init { load() }

    fun load() {
        _state.value = CompareState.Loading
        viewModelScope.launch {
            try {
                _state.value = CompareState.Content(backend.compare(friendId, gameId))
            } catch (e: Unauthorized) {
                onUnauthorized()
            } catch (e: NotFound) {
                _state.value = CompareState.NotFound
            } catch (e: Exception) {
                _state.value = CompareState.Error
            }
        }
    }
}
