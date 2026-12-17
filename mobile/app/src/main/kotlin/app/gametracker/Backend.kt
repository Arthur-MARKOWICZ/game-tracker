package app.gametracker

import app.gametracker.api.apis.AuthApi
import app.gametracker.api.apis.FriendsApi
import app.gametracker.api.apis.GamesApi
import app.gametracker.api.apis.UserApi
import app.gametracker.api.models.Achievement
import app.gametracker.api.models.AchievementComparison
import app.gametracker.api.models.Friend
import app.gametracker.api.models.FriendRequests
import app.gametracker.api.models.SendFriendRequestRequest
import app.gametracker.api.models.SharedGame
import app.gametracker.api.models.Game
import app.gametracker.api.models.User
import okhttp3.Call

interface Backend {
    suspend fun me(): User
    suspend fun games(filter: GamesApi.FilterListGames?, sort: GamesApi.SortListGames, order: GamesApi.OrderListGames): List<Game>
    suspend fun achievements(gameId: String): List<Achievement>
    suspend fun logout()
    suspend fun friends(): List<Friend>
    suspend fun friendRequests(): FriendRequests
    suspend fun sendFriendRequest(steamId: String)
    suspend fun acceptFriend(userId: String)
    suspend fun removeFriend(userId: String)
    suspend fun friendGames(userId: String): List<Game>
    suspend fun sharedGames(userId: String): List<SharedGame>
    suspend fun compare(userId: String, gameId: String): List<AchievementComparison>
}

class ApiBackend(baseUrl: String, client: Call.Factory) : Backend {
    private val user = UserApi(baseUrl, client)
    private val games = GamesApi(baseUrl, client)
    private val auth = AuthApi(baseUrl, client)
    private val friends = FriendsApi(baseUrl, client)

    private suspend fun <T> call(block: suspend () -> T): T =
        try { block() } catch (e: Exception) { throw mapError(e) }

    override suspend fun me() = call { user.getMe() }
    override suspend fun games(filter: GamesApi.FilterListGames?, sort: GamesApi.SortListGames, order: GamesApi.OrderListGames) =
        call { games.listGames(filter, sort, order) }
    override suspend fun achievements(gameId: String) = call { games.listAchievements(gameId) }
    override suspend fun logout() = call { auth.logout() }

    override suspend fun friends() = call { friends.listFriends() }
    override suspend fun friendRequests() = call { friends.listFriendRequests() }
    override suspend fun sendFriendRequest(steamId: String) = call { friends.sendFriendRequest(SendFriendRequestRequest(steamId)) }
    override suspend fun acceptFriend(userId: String) = call { friends.acceptFriendRequest(userId) }
    override suspend fun removeFriend(userId: String) = call { friends.removeFriend(userId) }
    override suspend fun friendGames(userId: String) = call { friends.listFriendGames(userId) }
    override suspend fun sharedGames(userId: String) = call { friends.listSharedGames(userId) }
    override suspend fun compare(userId: String, gameId: String) = call { friends.compareAchievements(userId, gameId) }
}
