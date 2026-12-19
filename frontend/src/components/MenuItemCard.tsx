import { money, type MenuItem } from "../api/client";

export default function MenuItemCard({ item, onAdd }: { item: MenuItem; onAdd: (i: MenuItem) => void }) {
  return (
    <article className="card row">
      <div>
        <h3>{item.name}</h3>
        <p className="muted">{item.description}</p>
        <strong>{money(item.priceCents)}</strong>
      </div>
      <button className="btn" onClick={() => onAdd(item)}>Add</button>
    </article>
  );
}
