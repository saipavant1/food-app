import { api, type Restaurant } from "../api/client";
import { useFetch } from "../hooks/useFetch";
import { useCart } from "../hooks/useCart";
import MenuItemCard from "../components/MenuItemCard";
import { ErrorMessage, Loading } from "../components/Status";

export default function RestaurantMenu({ restaurant, onBack }: { restaurant: Restaurant; onBack: () => void }) {
  const { data, error, loading } = useFetch(() => api.menu(restaurant.id), [restaurant.id]);
  const { dispatch } = useCart();
  return (
    <section>
      <button className="link" onClick={onBack}>← Back</button>
      <h2>{restaurant.name}</h2>
      {loading && <Loading />}
      {error && <ErrorMessage message={error} />}
      <div className="stack">
        {data?.map((m) => (
          <MenuItemCard
            key={m.id}
            item={m}
            onAdd={(item) => { dispatch({ type: "add", item }); api.track("add_to_cart", { menu_item_id: item.id, restaurant_id: item.restaurantId }); }}
          />
        ))}
      </div>
    </section>
  );
}
