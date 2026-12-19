import { useState, type FormEvent } from "react";
import { loadStripe } from "@stripe/stripe-js";
import { Elements, PaymentElement, useElements, useStripe } from "@stripe/react-stripe-js";
import { money } from "../api/client";

const publishableKey = import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY as string | undefined;
const stripePromise = publishableKey ? loadStripe(publishableKey) : null;

function Form({ totalCents, onPaid }: { totalCents: number; onPaid: () => void }) {
  const stripe = useStripe();
  const elements = useElements();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (!stripe || !elements) return;
    setBusy(true);
    setError(null);
    // Stay on the page unless the payment method needs a redirect (e.g. 3DS bank page).
    const { error } = await stripe.confirmPayment({
      elements,
      redirect: "if_required",
      confirmParams: { return_url: window.location.origin },
    });
    setBusy(false);
    if (error) setError(error.message ?? "Payment failed");
    else onPaid();
  }

  return (
    <form onSubmit={submit} className="stack">
      <PaymentElement />
      <button className="btn" disabled={!stripe || busy}>{busy ? "Processing…" : `Pay ${money(totalCents)}`}</button>
      {error && <p className="error">{error}</p>}
    </form>
  );
}

export default function PaymentForm(props: { clientSecret: string; totalCents: number; onPaid: () => void }) {
  if (!stripePromise) return <p className="error">VITE_STRIPE_PUBLISHABLE_KEY is not set</p>;
  return (
    <Elements stripe={stripePromise} options={{ clientSecret: props.clientSecret }}>
      <Form totalCents={props.totalCents} onPaid={props.onPaid} />
    </Elements>
  );
}
