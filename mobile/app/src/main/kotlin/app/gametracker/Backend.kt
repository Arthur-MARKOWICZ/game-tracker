package app.gametracker

import app.gametracker.api.apis.AuthApi
import app.gametracker.api.apis.GamesApi
import app.gametracker.api.apis.UserApi
import app.gametracker.api.models.Achievement
import app.gametracker.api.models.Game
import app.gametracker.api.models.User
import okhttp3.Call

interface Backend {
    suspend fun me(): User
    suspend fun games(filter: GamesApi.FilterListGames?, sort: GamesApi.SortListGames, order: GamesApi.OrderListGames): List<Game>
    suspend fun achievements(gameId: String): List<Achievement>
    suspend fun logout()
}

class ApiBackend(baseUrl: String, client: Call.Factory) : Backend {
    private val user = UserApi(baseUrl, client)
    private val games = GamesApi(baseUrl, client)
    private val auth = AuthApi(baseUrl, client)

    private suspend fun <T> call(block: suspend () -> T): T =
        try { block() } catch (e: Exception) { throw mapError(e) }

    override suspend fun me() = call { user.getMe() }
    override suspend fun games(filter: GamesApi.FilterListGames?, sort: GamesApi.SortListGames, order: GamesApi.OrderListGames) =
        call { games.listGames(filter, sort, order) }
    override suspend fun achievements(gameId: String) = call { games.listAchievements(gameId) }
    override suspend fun logout() = call { auth.logout() }
}
