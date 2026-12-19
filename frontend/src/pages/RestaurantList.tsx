import { api, type Restaurant } from "../api/client";
import { useFetch } from "../hooks/useFetch";
import RestaurantCard from "../components/RestaurantCard";
import { ErrorMessage, Loading } from "../components/Status";

export default function RestaurantList({ onOpen }: { onOpen: (r: Restaurant) => void }) {
  const { data, error, loading } = useFetch(api.restaurants, []);
  if (loading) return <Loading />;
  if (error) return <ErrorMessage message={error} />;
  return (
    <section>
      <h2>Restaurants near you</h2>
      <div className="grid">
        {data!.map((r) => <RestaurantCard key={r.id} restaurant={r} onOpen={onOpen} />)}
      </div>
    </section>
  );
}
