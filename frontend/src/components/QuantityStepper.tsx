export default function QuantityStepper({ value, onInc, onDec }: { value: number; onInc: () => void; onDec: () => void }) {
  return (
    <span className="stepper">
      <button onClick={onDec} aria-label="decrease">−</button>
      <span>{value}</span>
      <button onClick={onInc} aria-label="increase">+</button>
    </span>
  );
}
