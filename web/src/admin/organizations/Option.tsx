import { RadioGroup, Radio } from "@parcel/ui";
import s from "../policy/Policy.module.css";
export function Option({
  label,
  choice,
  override,
  change,
}: {
  label: string;
  choice: string;
  override: boolean;
  change: (value: boolean) => void;
}) {
  return (
    <RadioGroup
      aria-label={label}
      className={s.choice}
      data-public
      value={override ? "own" : "default"}
      onChange={(v) => change(v === "own")}
    >
      <Radio value="default">{choice}</Radio>
      <Radio value="own">Set {label.toLowerCase()}</Radio>
    </RadioGroup>
  );
}
