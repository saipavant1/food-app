import { useCart } from "../hooks/useCart";
import { useAuth } from "../hooks/useAuth";

export default function Header({ onHome, onCart }: { onHome: () => void; onCart: () => void }) {
  const { count } = useCart();
  const { user, logout } = useAuth();
  return (
    <header className="header">
      <button className="logo" onClick={onHome}>🍽️ FoodApp</button>
      <div className="row">
        {user && <span className="muted">{user.name || user.email}</span>}
        {user && <button className="link" onClick={logout}>Sign out</button>}
        <button className="btn" onClick={onCart}>Cart ({count})</button>
      </div>
    </header>
  );
}
