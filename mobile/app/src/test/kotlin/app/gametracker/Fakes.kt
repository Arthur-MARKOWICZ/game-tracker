package app.gametracker

import app.gametracker.api.apis.GamesApi.FilterListGames
import app.gametracker.api.apis.GamesApi.OrderListGames
import app.gametracker.api.apis.GamesApi.SortListGames
import app.gametracker.api.models.Achievement
import app.gametracker.api.models.Game
import app.gametracker.api.models.User

fun game(id: String, completion: Float? = 50f) = Game(id = id, provider = Game.Provider.STEAM, name = id, hoursPlayed = 10f, playingNow = false, completionPercent = completion)

class FakeBackend : Backend {
    var meResult: () -> User = { User("1", "76561", "Ana", true) }
    var gamesResult: () -> List<Game> = { emptyList() }
    var achievementsResult: () -> List<Achievement> = { emptyList() }
    var logoutCalls = 0
    val gamesCalls = mutableListOf<Triple<FilterListGames?, SortListGames, OrderListGames>>()

    override suspend fun me() = meResult()
    override suspend fun games(filter: FilterListGames?, sort: SortListGames, order: OrderListGames): List<Game> {
        gamesCalls += Triple(filter, sort, order)
        return gamesResult()
    }
    override suspend fun achievements(gameId: String) = achievementsResult()
    override suspend fun logout() { logoutCalls++ }
}
