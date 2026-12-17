import { Route, Routes } from "react-router-dom";
import { ComparePage } from "./pages/ComparePage";
import { DashboardPage } from "./pages/DashboardPage";
import { FriendPage } from "./pages/FriendPage";
import { FriendsPage } from "./pages/FriendsPage";
import { GamePage } from "./pages/GamePage";
import { LibraryPage } from "./pages/LibraryPage";
import { LoginPage } from "./pages/LoginPage";

export function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/dashboard" element={<DashboardPage />} />
      <Route path="/games/:gameId" element={<GamePage />} />
      <Route path="/friends" element={<FriendsPage />} />
      <Route path="/friends/:userId" element={<FriendPage />} />
      <Route path="/friends/:userId/games/:gameId" element={<ComparePage />} />
      <Route path="/" element={<LibraryPage />} />
    </Routes>
  );
}
