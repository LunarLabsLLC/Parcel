import {
  Checkbox,
  ComboBox,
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
  type CheckboxProps,
} from "react-aria-components";
import { Icon, type Glyph } from "../icons";
import s from "./Fields.module.css";

export function Check({ children, ...props }: CheckboxProps) {
  return (
    <Checkbox className={s.check} {...props}>
      {(state) => (
        <>
          <span className={s.indicator}>
            {state.isIndeterminate ? <Icon name="minus" /> : state.isSelected ? <Icon name="tick" /> : null}
          </span>
          {typeof children === "function" ? children(state) : children}
        </>
      )}
    </Checkbox>
  );
}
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
      <Popover className="popup">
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

export function Combo({
  name,
  label,
  value,
  options,
  onInputChange,
  onChange,
  placeholder = "Any actor…",
  empty = "No matches.",
}: {
  name: string;
  label: string;
  value?: string;
  options: Choice[];
  onInputChange?: (text: string) => void;
  onChange?: (value: string) => void;
  placeholder?: string;
  empty?: string;
}) {
  return (
    <ComboBox
      className={s.field}
      name={name}
      defaultValue={value}
      {...(onInputChange
        ? {
            items: options,
            onInputChange,
            onChange: (key: string | number | null) => onChange?.(String(key ?? "")),
          }
        : { defaultItems: options })}
      menuTrigger="focus"
    >
      <Label>{label}</Label>
      <div className={s.input}>
        <Input placeholder={placeholder} />
        <Trigger aria-label={onInputChange ? "Show options" : "Show actors"}>
          <Icon name="arrow-down4" />
        </Trigger>
      </div>
      <Popover className="popup">
        <ListBox<Choice> renderEmptyState={() => empty}>
          {(item) => (
            <ListBoxItem className="option" id={item.id} textValue={item.label}>
              {item.icon && <Icon name={item.icon} />}
              {item.label}
            </ListBoxItem>
          )}
        </ListBox>
      </Popover>
    </ComboBox>
  );
}
