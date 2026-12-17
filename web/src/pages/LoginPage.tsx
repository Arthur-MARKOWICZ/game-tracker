import { loginHref } from "../api/client";

export function LoginPage() {
  return (
    <main className="login">
      <h1 className="title">game-tracker</h1>
      <p>Suas horas e conquistas em um só lugar.</p>
      <a className="btn primary" href={loginHref()} style={{ display: "inline-grid", placeItems: "center" }}>
        Entrar com a Steam
      </a>
    </main>
  );
}
