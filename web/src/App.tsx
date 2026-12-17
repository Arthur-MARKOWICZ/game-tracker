import { Route, Routes } from "react-router-dom";
import { GamePage } from "./pages/GamePage";
import { LibraryPage } from "./pages/LibraryPage";
import { LoginPage } from "./pages/LoginPage";

export function App() {
  return (
    <Routes>
      <Route path="/login" element={<LoginPage />} />
      <Route path="/games/:gameId" element={<GamePage />} />
      <Route path="/" element={<LibraryPage />} />
    </Routes>
  );
}
