package app.gametracker

import app.gametracker.api.infrastructure.ClientException
import app.gametracker.api.models.FriendRequests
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
class FriendsTest {
    private val backend = FakeBackend()

    @Before fun setUp() = Dispatchers.setMain(UnconfinedTestDispatcher())
    @After fun tearDown() = Dispatchers.resetMain()

    @Test fun `carrega amigos e pedidos`() {
        backend.friendsResult = { listOf(friend("b")) }
        backend.requestsResult = { FriendRequests(listOf(friend("c")), listOf(friend("d"))) }
        val s = FriendsViewModel(backend) {}.state.value
        assertEquals(listOf("b"), s.friends.map { it.id })
        assertEquals(listOf("c"), s.incoming.map { it.id })
        assertEquals(listOf("d"), s.outgoing.map { it.id })
    }

    @Test fun `envio com sucesso recarrega e avisa, erro vira mensagem`() {
        val vm = FriendsViewModel(backend) {}
        var sent = 0
        vm.send(" 765 ") { sent++ }
        assertEquals(listOf("send:765"), backend.friendOps)
        assertEquals(1, sent)
        backend.sendResult = { throw ClientException(statusCode = 409) }
        vm.send("765")
        assertTrue(vm.state.value.sendError!!.contains("Já existe"))
        backend.sendResult = { throw NotFound() }
        vm.send("765")
        assertTrue(vm.state.value.sendError!!.contains("não encontrado"))
        vm.send("   ")
        assertEquals(3, backend.friendOps.size)
    }

    @Test fun `aceitar e remover chamam a API`() {
        val vm = FriendsViewModel(backend) {}
        vm.accept("c")
        vm.remove("d")
        assertEquals(listOf("accept:c", "remove:d"), backend.friendOps)
    }

    @Test fun `401 aciona o callback`() {
        var called = 0
        backend.friendsResult = { throw Unauthorized() }
        FriendsViewModel(backend) { called++ }
        assertEquals(1, called)
    }

    @Test fun `amigo carrega em comum e 404 vira nao encontrado`() {
        backend.sharedResult = { listOf(shared("g")) }
        val c = FriendViewModel("b", backend) {}.state.value as FriendState.Content
        assertEquals(listOf("g"), c.shared.map { it.gameId })
        backend.sharedResult = { throw NotFound() }
        assertEquals(FriendState.NotFound, FriendViewModel("b", backend) {}.state.value)
        backend.sharedResult = { throw java.io.IOException() }
        assertEquals(FriendState.Error, FriendViewModel("b", backend) {}.state.value)
    }

    @Test fun `comparacao conta cada lado e trata 404 e 401`() {
        backend.compareResult = { listOf(row("a", true, false), row("b", true, true)) }
        val c = CompareViewModel("b", "g", backend) {}.state.value as CompareState.Content
        assertEquals(2, c.mine)
        assertEquals(1, c.theirs)
        backend.compareResult = { throw NotFound() }
        assertEquals(CompareState.NotFound, CompareViewModel("b", "g", backend) {}.state.value)
        var called = 0
        backend.compareResult = { throw Unauthorized() }
        CompareViewModel("b", "g", backend) { called++ }
        assertEquals(1, called)
    }

    @Test fun `mensagens de envio`() {
        assertTrue(sendErrorMessage(ClientException(statusCode = 400)).contains("SteamID"))
        assertEquals("Não foi possível enviar o pedido.", sendErrorMessage(java.io.IOException()))
    }
}
