import type { Restaurant } from "../api/client";

export default function RestaurantCard({ restaurant, onOpen }: { restaurant: Restaurant; onOpen: (r: Restaurant) => void }) {
  return (
    <article className="card clickable" onClick={() => onOpen(restaurant)}>
      <h3>{restaurant.name}</h3>
      <p className="muted">{restaurant.cuisine}</p>
      <span className="badge">★ {restaurant.rating.toFixed(1)}</span>
    </article>
  );
}
