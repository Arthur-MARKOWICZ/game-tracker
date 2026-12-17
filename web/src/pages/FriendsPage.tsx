import { useState } from "react";
import { Link, Navigate } from "react-router-dom";
import { UnauthorizedError } from "../api/client";
import { HttpError, useFriendActions, useFriendRequests, useFriends } from "../api/queries";

const SEND_ERRORS: Record<number, string> = {
  400: "Informe um SteamID válido que não seja o seu.",
  404: "Usuário não encontrado: a pessoa precisa já ter entrado no game-tracker.",
  409: "Já existe um pedido ou uma amizade com esse usuário.",
};

type Person = { id: string; displayName: string };

export function FriendsPage() {
  const friends = useFriends();
  const requests = useFriendRequests();
  const { send, accept, remove } = useFriendActions();
  const [steamId, setSteamId] = useState("");

  if ([friends.error, requests.error, send.error, accept.error, remove.error].some((e) => e instanceof UnauthorizedError)) {
    return <Navigate to="/login" replace />;
  }
  const sendError = send.error instanceof HttpError ? (SEND_ERRORS[send.error.status] ?? "Não foi possível enviar o pedido.") : send.error ? "Não foi possível enviar o pedido." : null;

  return (
    <main className="main detail">
      <Link to="/" className="btn back">← Biblioteca</Link>
      <header className="head"><h1>Amigos</h1></header>

      <form
        aria-label="Adicionar amigo"
        onSubmit={(e) => {
          e.preventDefault();
          const id = steamId.trim();
          if (id) send.mutate(id, { onSuccess: () => setSteamId("") });
        }}
      >
        <label className="eyebrow" htmlFor="steamid">SteamID do amigo</label>
        <div className="row">
          <input id="steamid" className="btn" value={steamId} onChange={(e) => setSteamId(e.target.value)} inputMode="numeric" />
          <button className="btn primary" type="submit" disabled={send.isPending}>Enviar pedido</button>
        </div>
        <p className="hint">Ao ser aceito, seu amigo passa a ver seus jogos, horas e conquistas.</p>
        {sendError && <p role="alert" className="error">{sendError}</p>}
      </form>

      {(accept.isError || remove.isError) && <p role="alert" className="error">Não foi possível concluir a ação; a lista foi atualizada.</p>}
      {(friends.isPending || requests.isPending) && <p className="state" role="status">Carregando…</p>}
      {(friends.isError || requests.isError) && (
        <div className="state" role="alert">
          <p>Não foi possível carregar seus amigos.</p>
          <button className="btn primary" onClick={() => { friends.refetch(); requests.refetch(); }}>Tentar de novo</button>
        </div>
      )}
      {requests.data && (
        <>
          <PeopleSection title="Pedidos recebidos" list={requests.data.incoming}>
            {(p) => (
              <>
                <button className="btn primary" onClick={() => accept.mutate(p.id)}>Aceitar</button>
                <button className="btn" onClick={() => remove.mutate(p.id)}>Recusar</button>
              </>
            )}
          </PeopleSection>
          <PeopleSection title="Pedidos enviados" list={requests.data.outgoing}>
            {(p) => <button className="btn" onClick={() => remove.mutate(p.id)}>Cancelar</button>}
          </PeopleSection>
        </>
      )}
      {friends.data && (
        <section aria-label="Amigos">
          <h2 className="eyebrow">Amigos ({friends.data.length})</h2>
          {friends.data.length === 0 ? (
            <p className="state">Você ainda não tem amigos. Envie um pedido com o SteamID de quem já usa o game-tracker.</p>
          ) : (
            <ul className="people">
              {friends.data.map((f) => (
                <li key={f.id}>
                  <Link to={`/friends/${encodeURIComponent(f.id)}`} className="name">{f.displayName}</Link>
                  <button className="btn" onClick={() => remove.mutate(f.id)} aria-label={`Remover ${f.displayName}`}>Remover</button>
                </li>
              ))}
            </ul>
          )}
        </section>
      )}
    </main>
  );
}

function PeopleSection({ title, list, children }: { title: string; list: Person[]; children: (p: Person) => React.ReactNode }) {
  if (list.length === 0) return null;
  return (
    <section aria-label={title}>
      <h2 className="eyebrow">{title} ({list.length})</h2>
      <ul className="people">
        {list.map((p) => <li key={p.id}><span className="name">{p.displayName}</span>{children(p)}</li>)}
      </ul>
    </section>
  );
}
