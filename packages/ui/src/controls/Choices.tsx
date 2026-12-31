import { useEffect, useState } from "react";
import {
  ComboBox,
  Group,
  ListBoxSection,
  Header,
  FieldError,
  Input,
  Label,
  ListBox,
  ListBoxItem,
  Popover,
  Select,
  SelectValue,
  Text,
  Button as Trigger,
  Radio,
  RadioGroup,
} from "react-aria-components";
import { Icon, type Glyph } from "../icons";
import s from "./Fields.module.css";

export type Choice = {
  id: string;
  label: string;
  detail?: string;
  divider?: boolean;
  disabled?: boolean;
  descriptionId?: string;
  icon?: Glyph;
};
type Options = {
  label: string;
  value: string;
  options: Choice[];
  onChange: (value: string) => void;
  hiddenLabel?: boolean;
  hint?: string;
  name?: string;
  disabled?: boolean;
  icon?: Glyph;
};
export function Choose({
  label,
  value,
  options,
  onChange,
  hiddenLabel,
  name,
  icon,
  disabled,
  hint,
  error,
  placeholder,
}: Options & { error?: string; placeholder?: string }) {
  return (
    <Select
      name={name}
      isDisabled={disabled}
      isInvalid={error ? true : undefined}
      placeholder={placeholder}
      aria-label={label}
      className={s.field}
      value={value || null}
      onChange={(key) => key != null && onChange(String(key))}
    >
      {!hiddenLabel && <Label>{label}</Label>}
      <Trigger className={s.input}>
        {icon && <Icon name={icon} />}
        <SelectValue className="truncate">{({ selectedText }) => selectedText || placeholder}</SelectValue>
        <Icon name="arrow-down4" />
      </Trigger>
      <Popover className="popup" style={{ minInlineSize: "var(--trigger-width)" }}>
        <ListBox items={options}>
          {(item) => (
            <ListBoxItem
              className="option"
              data-divider={item.divider || undefined}
              id={item.id}
              textValue={item.label}
              aria-label={item.detail ? item.label : undefined}
              isDisabled={item.disabled}
              aria-describedby={item.descriptionId}
            >
              {({ isSelected }) => (
                <>
                  {item.detail ? (
                    <span className="stack tight">
                      {item.label}
                      <small>{item.detail}</small>
                    </span>
                  ) : (
                    item.label
                  )}
                  {isSelected && <Icon name="tick" />}
                </>
              )}
            </ListBoxItem>
          )}
        </ListBox>
      </Popover>
      {hint && <Text slot="description">{hint}</Text>}
      {error && (
        <FieldError className="error">
          <Icon name="danger" variant="bold" />
          <span role="alert">{error}</span>
        </FieldError>
      )}
    </Select>
  );
}
export function Segments({ label, value, options, onChange }: Options) {
  return (
    <RadioGroup
      className={s.segments}
      aria-label={label}
      orientation="horizontal"
      value={value}
      onChange={onChange}
    >
      {options.map((item) => (
        <Radio
          aria-describedby={item.descriptionId}
          isDisabled={item.disabled}
          key={item.id}
          value={item.id}
          aria-label={item.label}
        >
          {({ isSelected }) =>
            item.icon ? <Icon name={item.icon} variant={isSelected ? "bold" : "linear"} /> : item.label
          }
        </Radio>
      ))}
    </RadioGroup>
  );
}

function option(item: Choice) {
  return (
    <ListBoxItem key={item.id} className="option" id={item.id} textValue={item.label}>
      {item.icon && <Icon name={item.icon} />}
      {item.label}
    </ListBoxItem>
  );
}

function suspendHiddenTabStops() {
  const stops = new Map<HTMLElement, string | null>();
  function suspend() {
    for (const el of document.querySelectorAll<HTMLElement>('[aria-hidden="true"], [aria-hidden="true"] *')) {
      if (el.tabIndex >= 0) {
        stops.set(el, el.getAttribute("tabindex"));
        el.tabIndex = -1;
      }
    }
  }
  const observer = new MutationObserver(suspend);
  observer.observe(document.body, { childList: true, subtree: true });
  suspend();
  return () => {
    observer.disconnect();
    stops.forEach((index, el) => {
      if (index === null) el.removeAttribute("tabindex");
      else el.setAttribute("tabindex", index);
    });
  };
}

export function Combo({
  name,
  label,
  value,
  options,
  groups,
  onInputChange,
  onChange,
  placeholder = "Any actor…",
  empty = "No matches.",
}: {
  name: string;
  label: string;
  value?: string;
  options: Choice[];
  groups?: Record<string, Choice[]>;
  onInputChange?: (text: string) => void;
  onChange?: (value: string) => void;
  placeholder?: string;
  empty?: string;
}) {
  const Frame = groups ? Group : "div";
  const [open, setOpen] = useState(false);
  useEffect(() => {
    if (open) return suspendHiddenTabStops();
  }, [open]);
  return (
    <ComboBox
      onOpenChange={setOpen}
      className={s.field}
      name={name}
      defaultValue={value}
      onChange={(key) => onChange?.(String(key ?? ""))}
      {...(onInputChange ? { items: options, onInputChange } : groups ? {} : { defaultItems: options })}
      menuTrigger="focus"
    >
      <Label>{label}</Label>
      <Frame className={s.input}>
        <Input
          placeholder={placeholder}
          onKeyDownCapture={(event) => {
            if (event.key === "Tab") setOpen(false);
          }}
        />
        <Trigger aria-label={onInputChange || groups ? "Show options" : "Show actors"}>
          <Icon name="arrow-down4" />
        </Trigger>
      </Frame>
      <Popover className="popup" style={groups ? { minInlineSize: "var(--trigger-width)" } : undefined}>
        <ListBox<Choice> renderEmptyState={() => empty}>
          {groups ? (
            <>
              {options.map(option)}
              {Object.entries(groups).map(([title, choices]) => (
                <ListBoxSection key={title}>
                  <Header className={s.heading}>{title}</Header>
                  {choices.map(option)}
                </ListBoxSection>
              ))}
            </>
          ) : (
            option
          )}
        </ListBox>
      </Popover>
    </ComboBox>
  );
}
