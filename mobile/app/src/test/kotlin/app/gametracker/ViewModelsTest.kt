package app.gametracker

import app.gametracker.api.apis.GamesApi.FilterListGames
import app.gametracker.api.apis.GamesApi.OrderListGames
import app.gametracker.api.apis.GamesApi.SortListGames
import app.gametracker.api.models.Achievement
import app.gametracker.api.models.User
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class ViewModelsTest {
    private val backend = FakeBackend()

    @Before fun setUp() = Dispatchers.setMain(UnconfinedTestDispatcher())
    @After fun tearDown() = Dispatchers.resetMain()

    @Test fun `sessao existente abre logado`() {
        assertTrue(SessionViewModel(backend) {}.state.value is SessionState.LoggedIn)
    }

    @Test fun `erro de rede no me mostra falha com retry, nao login`() {
        backend.meResult = { throw java.io.IOException() }
        val vm = SessionViewModel(backend) {}
        assertEquals(SessionState.Failed, vm.state.value)
        backend.meResult = { User("1", "76561", "Ana", true) }
        vm.check()
        assertTrue(vm.state.value is SessionState.LoggedIn)
    }

    @Test fun `401 no me volta ao login e depois do login avisa`() {
        backend.meResult = { throw Unauthorized() }
        val vm = SessionViewModel(backend) {}
        assertEquals(SessionState.LoggedOut(), vm.state.value)
        vm.check(afterLogin = true)
        assertTrue((vm.state.value as SessionState.LoggedOut).message != null)
    }

    @Test fun `logout chama a API e limpa cookies mesmo se a API falhar`() {
        var cleared = 0
        val vm = SessionViewModel(backend) { cleared++ }
        vm.logout()
        assertEquals(1, backend.logoutCalls)
        assertEquals(1, cleared)
        assertEquals(SessionState.LoggedOut(), vm.state.value)
    }

    @Test fun `expired limpa cookies e vai ao login`() {
        var cleared = 0
        val vm = SessionViewModel(backend) { cleared++ }
        vm.expired()
        assertEquals(1, cleared)
        assertEquals(SessionState.LoggedOut(), vm.state.value)
    }

    @Test fun `biblioteca carrega e refaz a chamada com filtro e ordenacao`() {
        backend.gamesResult = { listOf(game("a")) }
        val vm = LibraryViewModel(backend) {}
        assertEquals(listOf("a"), vm.state.value.games.map { it.id })
        assertEquals(Triple(null, SortListGames.NAME, OrderListGames.ASC), backend.gamesCalls.last())
        vm.setFilter(FilterListGames.COMPLETED)
        assertEquals(Triple(FilterListGames.COMPLETED, SortListGames.NAME, OrderListGames.ASC), backend.gamesCalls.last())
        vm.setSort(SortListGames.HOURS)
        assertEquals(Triple(FilterListGames.COMPLETED, SortListGames.HOURS, OrderListGames.DESC), backend.gamesCalls.last())
    }

    @Test fun `biblioteca vazia e erro`() {
        val vm = LibraryViewModel(backend) {}
        assertTrue(vm.state.value.games.isEmpty() && !vm.state.value.error && !vm.state.value.loading)
        backend.gamesResult = { throw java.io.IOException() }
        vm.load()
        assertTrue(vm.state.value.error)
    }

    @Test fun `biblioteca 401 aciona o callback`() {
        var called = 0
        backend.gamesResult = { throw Unauthorized() }
        LibraryViewModel(backend) { called++ }
        assertEquals(1, called)
    }

    @Test fun `detalhe separa conquistas, 404 e vazio`() {
        backend.achievementsResult = { listOf(Achievement("1", "x", true), Achievement("2", "y", false)) }
        val c = DetailViewModel(game("g"), backend) {}.state.value as DetailState.Content
        assertEquals(1, c.unlocked.size)
        assertEquals(1, c.locked.size)
        backend.achievementsResult = { emptyList() }
        assertEquals(DetailState.Content(emptyList(), emptyList()), DetailViewModel(game("g", null), backend) {}.state.value)
        backend.achievementsResult = { throw NotFound() }
        assertEquals(DetailState.NotFound, DetailViewModel(game("g"), backend) {}.state.value)
    }
}
