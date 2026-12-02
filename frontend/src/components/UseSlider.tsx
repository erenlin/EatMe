// The "how much did you use" slider, shared by My Groceries cards and grocery details.
// It's controlled: the page keeps the grams and passes them in, already clamped.
// With only one unit left there is nothing to choose, so it shows that instead of
// a slider that can't move.
import { useId } from "react";
import { canChooseAmount, sliderRange, useAmountLabel, type Usable } from "../utils/useAmount";
import "../styles/UseSlider.css";

type Props = {
  grocery: Usable;
  itemName: string; // for the screen-reader label, e.g. "Apple"
  grams: number;
  disabled?: boolean;
  // Visible text above the slider, e.g. "How much to use". Leave it out where the
  // page already has its own heading for the slider.
  label?: string;
  onChange: (grams: number) => void;
};

export default function UseSlider({ grocery, itemName, grams, disabled, label, onChange }: Props) {
  const id = useId();
  const { min, max, step } = sliderRange(grocery);
  const extra = useAmountLabel(grams, grocery);
  const amount = `${grams}g${extra ? ` ${extra}` : ""}`;

  if (!canChooseAmount(grocery)) {
    return (
      <p className="use-slider-fixed">
        {grocery.unit_weight_grams > 0 ? `Only one left (${amount})` : `Only ${amount} left`}, so Use
        takes all of it.
      </p>
    );
  }

  return (
    <div className="use-slider-wrap">
      {label && (
        <label className="use-slider-title" htmlFor={id}>
          {label} <span className="use-slider-hint">(slide to use more than one)</span>
        </label>
      )}
      <div className="use-slider">
        <input
          id={id}
          type="range"
          className="use-slider-input"
          min={min}
          max={max}
          step={step}
          value={grams}
          disabled={disabled}
          aria-label={label ? undefined : `Grams to use from ${itemName}`}
          aria-valuetext={extra ? `${grams} grams, ${extra.replace("≈", "about ")}` : `${grams} grams`}
          onChange={(e) => onChange(Number(e.target.value))}
        />
        <span className="use-slider-label" aria-hidden="true">
          {amount}
        </span>
      </div>
    </div>
  );
}
