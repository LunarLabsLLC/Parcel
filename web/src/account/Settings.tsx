import { Check, Choose, RadioGroup, Radio, Segments, Icon } from "@parcel/ui";
import { contexts, presets } from "@parcel/tokens/accent.json";
import { accents, save, themes, usePreferences } from "./preferences";
import s from "./Settings.module.css";
const options = (values: Record<string, string>) =>
  Object.entries(values).map(([id, label]) => ({ id, label }));
export function Settings() {
  const p = usePreferences();
  const themeOptions = options(themes);
  const choices = (scheme: string) =>
    themeOptions.filter((t) => contexts[t.id as keyof typeof themes].scheme === scheme);
  return (
    <div className="scroll">
      <div className="content form">
        <div className="stack tight">
          <h2>Appearance</h2>
          <p className="muted small">These settings apply to all projects in this browser.</p>
        </div>
        <section className="stack">
          <h3>Theme</h3>
          <RadioGroup
            aria-label="Theme"
            className={s.themes}
            value={p.theme}
            onChange={(theme) => save({ theme })}
          >
            {[{ id: "system", label: "System" }, ...themeOptions].map(({ id, label }) => (
              <Radio key={id} value={id}>
                {({ isSelected }) => (
                  <>
                    <span
                      data-theme={id === "system" ? document.documentElement.dataset.theme : id}
                      className={s.sample}
                      style={
                        {
                          "--pc-accent-solid":
                            p.tones?.[
                              id === "system" ? (document.documentElement.dataset.theme ?? "light") : id
                            ]?.solid,
                          "--pc-focus":
                            p.tones?.[
                              id === "system" ? (document.documentElement.dataset.theme ?? "light") : id
                            ]?.focus,
                        } as React.CSSProperties
                      }
                    >
                      <span />
                      <span>
                        <b>Aa</b>
                        <i />
                      </span>
                    </span>
                    <span className="row">
                      {label}
                      {isSelected && <Icon name="tick-circle" variant="bold" />}
                    </span>
                  </>
                )}
              </Radio>
            ))}
          </RadioGroup>
          {p.theme === "system" && (
            <div className={s.pair}>
              <Choose
                label="Day theme"
                value={p.day}
                options={choices("light")}
                onChange={(day) => save({ day })}
              />
              <Choose
                label="Night theme"
                value={p.night}
                options={choices("dark")}
                onChange={(night) => save({ night })}
              />
            </div>
          )}
        </section>
        <section className="stack">
          <h3>Accent</h3>
          <RadioGroup
            aria-label="Accent"
            value={p.accent}
            onChange={(accent) => save({ accent: accent as keyof typeof accents })}
            className={s.accents}
          >
            {options(accents).map(({ id, label }) => (
              <Radio key={id} value={id}>
                <span
                  style={{
                    background:
                      id === "berry"
                        ? "var(--pc-brand-fold-3)"
                        : id === "custom"
                          ? p.custom
                          : presets[id as keyof typeof presets],
                  }}
                />
                {label}
              </Radio>
            ))}
          </RadioGroup>
          {p.accent === "custom" && (
            <label className="row">
              Custom color{" "}
              <input
                aria-label="Custom color"
                type="color"
                value={p.custom}
                onChange={(e) => save({ custom: e.currentTarget.value })}
              />
              <code>{p.custom}</code>
            </label>
          )}
        </section>
        <section className="stack">
          <h3>Density</h3>
          <Segments
            label="Density"
            value={p.density}
            options={options({ comfortable: "Comfortable", compact: "Compact" })}
            onChange={(density) => save({ density })}
          />
        </section>
        <section className="stack">
          <h3>Motion</h3>
          <Segments
            label="Motion"
            value={p.motion}
            options={options({ system: "System", full: "Full", reduced: "Reduced" })}
            onChange={(motion) => save({ motion })}
          />
        </section>
        <section className="stack">
          <h3>Keyboard</h3>
          <Check isSelected={p.shortcuts} onChange={(shortcuts) => save({ shortcuts })}>
            Enable single-key shortcuts
          </Check>
        </section>
      </div>
    </div>
  );
}
