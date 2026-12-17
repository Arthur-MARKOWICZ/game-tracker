package app.gametracker

import app.gametracker.api.apis.GamesApi.FilterListGames
import app.gametracker.api.apis.GamesApi.OrderListGames
import app.gametracker.api.apis.GamesApi.SortListGames
import app.gametracker.api.models.Achievement
import app.gametracker.api.models.AchievementComparison
import app.gametracker.api.models.AchievementSide
import app.gametracker.api.models.Friend
import app.gametracker.api.models.FriendRequests
import app.gametracker.api.models.SharedGame
import app.gametracker.api.models.SharedGameSide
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

    var friendsResult: () -> List<Friend> = { emptyList() }
    var requestsResult: () -> FriendRequests = { FriendRequests(emptyList(), emptyList()) }
    var sendResult: (String) -> Unit = {}
    var sharedResult: () -> List<SharedGame> = { emptyList() }
    var compareResult: () -> List<AchievementComparison> = { emptyList() }
    val friendOps = mutableListOf<String>()

    override suspend fun friends() = friendsResult()
    override suspend fun friendRequests() = requestsResult()
    override suspend fun sendFriendRequest(steamId: String) { friendOps += "send:$steamId"; sendResult(steamId) }
    override suspend fun acceptFriend(userId: String) { friendOps += "accept:$userId" }
    override suspend fun removeFriend(userId: String) { friendOps += "remove:$userId" }
    override suspend fun friendGames(userId: String): List<Game> = gamesResult()
    override suspend fun sharedGames(userId: String) = sharedResult()
    override suspend fun compare(userId: String, gameId: String) = compareResult()
}

fun friend(id: String) = Friend(id = id, displayName = id.uppercase())
fun side(unlocked: Boolean) = AchievementSide(unlocked = unlocked, unlockedAt = null)
fun row(id: String, mine: Boolean, theirs: Boolean) = AchievementComparison(id = id, name = id, hidden = false, rarityPercent = 1f, mine = side(mine), theirs = side(theirs))
fun shared(id: String) = SharedGame(gameId = id, provider = SharedGame.Provider.STEAM, name = id, mine = SharedGameSide(1f, null), theirs = SharedGameSide(2f, 50f))
