import { useState } from "react";
import { api, money, type OrderResult } from "../api/client";
import { useCart } from "../hooks/useCart";
import { useAuth } from "../hooks/useAuth";
import QuantityStepper from "../components/QuantityStepper";
import GoogleSignInButton from "../components/GoogleSignInButton";
import PaymentForm from "../components/PaymentForm";
import { ErrorMessage, Loading } from "../components/Status";

export default function Cart({ onDone }: { onDone: () => void }) {
  const { lines, restaurantId, totalCents, dispatch } = useCart();
  const { user, ready, logout } = useAuth();
  const [pending, setPending] = useState<OrderResult | null>(null);
  const [paidId, setPaidId] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);

  if (paidId) {
    return (
      <section>
        <h2>Payment received 🎉</h2>
        <p>Order #{paidId} is being confirmed. We'll have it on its way shortly.</p>
        <button className="btn" onClick={onDone}>Back to restaurants</button>
      </section>
    );
  }

  // Order created, waiting for card details.
  if (pending) {
    return (
      <section>
        <h2>Pay for order #{pending.id}</h2>
        <PaymentForm
          clientSecret={pending.clientSecret}
          totalCents={pending.totalCents}
          onPaid={() => { dispatch({ type: "clear" }); setPaidId(pending.id); }}
        />
      </section>
    );
  }

  if (lines.length === 0) return <section><h2>Your cart is empty</h2></section>;
  if (!ready) return <Loading />;

  async function checkout() {
    setError(null);
    try {
      setPending(await api.createOrder({
        restaurantId: restaurantId!,
        items: lines.map((l) => ({ menuItemId: l.item.id, quantity: l.quantity })),
      }));
    } catch (e) {
      const err = e as Error & { status?: number };
      if (err.status === 401) logout(); // session expired
      setError(err.message);
    }
  }

  return (
    <section>
      <h2>Your cart</h2>
      <div className="stack">
        {lines.map((l) => (
          <div className="card row" key={l.item.id}>
            <span>{l.item.name}</span>
            <QuantityStepper
              value={l.quantity}
              onInc={() => dispatch({ type: "add", item: l.item })}
              onDec={() => dispatch({ type: "remove", itemId: l.item.id })}
            />
            <strong>{money(l.item.priceCents * l.quantity)}</strong>
          </div>
        ))}
      </div>
      <p><strong>Total: {money(totalCents)}</strong></p>
      {user ? (
        <button className="btn" onClick={checkout}>Continue to payment</button>
      ) : (
        <>
          <p className="muted">Sign in to place your order.</p>
          <GoogleSignInButton />
        </>
      )}
      {error && <ErrorMessage message={error} />}
    </section>
  );
}
