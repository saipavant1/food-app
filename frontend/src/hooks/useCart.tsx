import { createContext, useContext, useMemo, useReducer, type ReactNode } from "react";
import type { MenuItem } from "../api/client";

interface Line { item: MenuItem; quantity: number }
interface State { restaurantId: number | null; lines: Line[] }
type Action =
  | { type: "add"; item: MenuItem }
  | { type: "remove"; itemId: number }
  | { type: "clear" };

function reducer(s: State, a: Action): State {
  switch (a.type) {
    case "add": {
      // A cart holds one restaurant at a time.
      const base = s.restaurantId === a.item.restaurantId ? s.lines : [];
      const existing = base.find((l) => l.item.id === a.item.id);
      const lines = existing
        ? base.map((l) => (l.item.id === a.item.id ? { ...l, quantity: l.quantity + 1 } : l))
        : [...base, { item: a.item, quantity: 1 }];
      return { restaurantId: a.item.restaurantId, lines };
    }
    case "remove": {
      const lines = s.lines
        .map((l) => (l.item.id === a.itemId ? { ...l, quantity: l.quantity - 1 } : l))
        .filter((l) => l.quantity > 0);
      return { restaurantId: lines.length ? s.restaurantId : null, lines };
    }
    case "clear":
      return { restaurantId: null, lines: [] };
  }
}

const Ctx = createContext<ReturnType<typeof useValue> | null>(null);

function useValue() {
  const [state, dispatch] = useReducer(reducer, { restaurantId: null, lines: [] });
  const totalCents = useMemo(() => state.lines.reduce((t, l) => t + l.item.priceCents * l.quantity, 0), [state.lines]);
  const count = useMemo(() => state.lines.reduce((t, l) => t + l.quantity, 0), [state.lines]);
  return { ...state, totalCents, count, dispatch };
}

export function CartProvider({ children }: { children: ReactNode }) {
  return <Ctx.Provider value={useValue()}>{children}</Ctx.Provider>;
}

export function useCart() {
  const v = useContext(Ctx);
  if (!v) throw new Error("useCart must be used inside CartProvider");
  return v;
}
