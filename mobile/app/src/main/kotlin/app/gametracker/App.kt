package app.gametracker

import androidx.compose.runtime.Composable
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.remember
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.lifecycle.viewmodel.initializer
import androidx.lifecycle.viewmodel.viewModelFactory
import androidx.navigation3.runtime.entryProvider
import androidx.navigation3.ui.NavDisplay
import app.gametracker.api.models.Friend
import app.gametracker.api.models.Game
import app.gametracker.api.models.SharedGame
import okhttp3.OkHttpClient

// Sem DI: um container à mão basta para três telas.
class AppContainer {
    val apiUrl = BuildConfig.API_URL
    val cookies = WebViewCookieStore()
    val backend: Backend = ApiBackend(apiUrl, OkHttpClient.Builder().cookieJar(StoreCookieJar(cookies)).build())
}

private data object LibraryRoute
private data class DetailRoute(val game: Game)
private data object FriendsRoute
private data class FriendRoute(val friend: Friend)
private data class CompareRoute(val friend: Friend, val game: SharedGame)

@Composable
fun App(container: AppContainer) {
    val session = viewModel<SessionViewModel> { SessionViewModel(container.backend, container.cookies::clear) }
    val state = session.state.collectAsStateValue()
    when (state) {
        SessionState.Checking -> Centered { androidx.compose.material3.CircularProgressIndicator() }
        SessionState.Failed -> Message("Sem conexão com o servidor.", "Tentar de novo") { session.check() }
        is SessionState.LoggedOut -> LoginScreen(container.apiUrl, state.message) { session.check(afterLogin = true) }
        is SessionState.LoggedIn -> {
            val back = remember { mutableStateListOf<Any>(LibraryRoute) }
            NavDisplay(
                backStack = back,
                onBack = { back.removeLastOrNull() },
                entryProvider = entryProvider {
                    entry<LibraryRoute> {
                        val vm = viewModel<LibraryViewModel>(key = "library-${state.epoch}") { LibraryViewModel(container.backend, session::expired) }
                        LibraryScreen(vm, state.user.displayName, onLogout = session::logout, onFriends = { back.add(FriendsRoute) }) { back.add(DetailRoute(it)) }
                    }
                    entry<DetailRoute> { key ->
                        val vm = viewModel<DetailViewModel>(key = "detail-${state.epoch}-${key.game.id}", factory = viewModelFactory {
                            initializer { DetailViewModel(key.game, container.backend, session::expired) }
                        })
                        DetailScreen(vm) { back.removeLastOrNull() }
                    }
                    entry<FriendsRoute> {
                        val vm = viewModel<FriendsViewModel>(key = "friends-${state.epoch}") { FriendsViewModel(container.backend, session::expired) }
                        FriendsScreen(vm, onBack = { back.removeLastOrNull() }) { back.add(FriendRoute(it)) }
                    }
                    entry<FriendRoute> { key ->
                        val vm = viewModel<FriendViewModel>(key = "friend-${state.epoch}-${key.friend.id}", factory = viewModelFactory {
                            initializer { FriendViewModel(key.friend.id, container.backend, session::expired) }
                        })
                        FriendScreen(key.friend, vm, onBack = { back.removeLastOrNull() }) { back.add(CompareRoute(key.friend, it)) }
                    }
                    entry<CompareRoute> { key ->
                        val vm = viewModel<CompareViewModel>(key = "compare-${state.epoch}-${key.friend.id}-${key.game.gameId}", factory = viewModelFactory {
                            initializer { CompareViewModel(key.friend.id, key.game.gameId, container.backend, session::expired) }
                        })
                        CompareScreen(key.game.name, vm) { back.removeLastOrNull() }
                    }
                },
            )
        }
    }
}
