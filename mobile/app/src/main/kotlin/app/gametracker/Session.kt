package app.gametracker

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import app.gametracker.api.models.User
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

sealed interface SessionState {
    data object Checking : SessionState
    data class LoggedOut(val message: String? = null) : SessionState
    data class LoggedIn(val user: User, val epoch: Int) : SessionState
    data object Failed : SessionState
}

class SessionViewModel(private val backend: Backend, private val clearCookies: () -> Unit) : ViewModel() {
    private val _state = MutableStateFlow<SessionState>(SessionState.Checking)
    val state: StateFlow<SessionState> = _state

    private var epoch = 0 // cada login novo gera ViewModels novos nas telas

    init { check() }

    /** Confirma a sessão com GET /me (ao abrir o app e depois do login na WebView). */
    fun check(afterLogin: Boolean = false) {
        _state.value = SessionState.Checking
        viewModelScope.launch {
            _state.value = try {
                SessionState.LoggedIn(backend.me(), ++epoch)
            } catch (e: Unauthorized) {
                SessionState.LoggedOut(if (afterLogin) "Não foi possível confirmar o login. Tente de novo." else null)
            } catch (e: Exception) {
                SessionState.Failed
            }
        }
    }

    /** Qualquer 401 da API: descarta cookies e volta ao login. */
    fun expired() {
        clearCookies()
        _state.value = SessionState.LoggedOut()
    }

    fun logout() {
        viewModelScope.launch {
            runCatching { backend.logout() }
            expired()
        }
    }
}
