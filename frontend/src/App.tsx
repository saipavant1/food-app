import { useState } from "react";
import type { Restaurant } from "./api/client";
import Header from "./components/Header";
import RestaurantList from "./pages/RestaurantList";
import RestaurantMenu from "./pages/RestaurantMenu";
import Cart from "./pages/Cart";

type View = { name: "list" } | { name: "menu"; restaurant: Restaurant } | { name: "cart" };

export default function App() {
  const [view, setView] = useState<View>({ name: "list" });
  return (
    <>
      <Header onHome={() => setView({ name: "list" })} onCart={() => setView({ name: "cart" })} />
      <main className="container">
        {view.name === "list" && <RestaurantList onOpen={(restaurant) => setView({ name: "menu", restaurant })} />}
        {view.name === "menu" && <RestaurantMenu restaurant={view.restaurant} onBack={() => setView({ name: "list" })} />}
        {view.name === "cart" && <Cart onDone={() => setView({ name: "list" })} />}
      </main>
    </>
  );
}
