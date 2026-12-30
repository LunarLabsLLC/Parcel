import {
  Checkbox,
  type CheckboxProps,
  FieldError,
  Input,
  Label,
  Text,
  TextField,
  TextArea,
  type TextFieldProps,
} from "react-aria-components";
import { useState, type ReactNode } from "react";
import { Icon, type Glyph } from "../icons";
import { Button } from "./Button";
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

export function Field({
  label,
  labelAction,
  hint,
  icon,
  hiddenLabel,
  concealed,
  fixed,
  mono,
  rows,
  error,
  placeholder,
  children,
  ...props
}: TextFieldProps & {
  label: ReactNode;
  labelAction?: ReactNode;
  hint?: string;
  icon?: Glyph;
  hiddenLabel?: boolean;
  concealed?: boolean;
  fixed?: boolean;
  mono?: boolean;
  rows?: number;
  error?: string;
  placeholder?: string;
}) {
  const [visible, setVisible] = useState(false);
  const [caps, setCaps] = useState(false);
  const secret = props.type === "password";
  return (
    <TextField
      {...props}
      isReadOnly={fixed || props.isReadOnly}
      data-fixed={fixed || undefined}
      isInvalid={error ? true : props.isInvalid}
      type={visible ? "text" : props.type}
      className={s.field}
    >
      {labelAction ? (
        <div className="row">
          <Label className="grow">{label}</Label>
          {labelAction}
        </div>
      ) : (
        <Label className={hiddenLabel ? "sr" : undefined}>{label}</Label>
      )}
      <div className={s.input}>
        {icon && <Icon name={icon} />}
        {rows ? (
          <TextArea className={mono ? "mono" : undefined} rows={rows} placeholder={placeholder} />
        ) : (
          <Input
            placeholder={placeholder}
            className={mono ? "mono" : undefined}
            onKeyUp={(event) => {
              if (secret) setCaps(event.getModifierState("CapsLock"));
            }}
            onBlur={() => setCaps(false)}
          />
        )}
        {secret && !concealed && (
          <Button
            size="sm"
            variant="quiet"
            tip={visible ? "Hide password" : "Show password"}
            tipCloseDelay={0}
            icon={visible ? "eye-slash" : "eye"}
            onPress={() => setVisible(!visible)}
          />
        )}
        {children as ReactNode}
      </div>
      {hint && <Text slot="description">{hint}</Text>}
      {caps && <Text role="status">Caps Lock is on.</Text>}
      {(!props.isInvalid || error) && (
        <FieldError className="error">
          {({ validationErrors }) => (
            <>
              <Icon name="danger" variant="bold" />
              {error || validationErrors.join(" ")}
            </>
          )}
        </FieldError>
      )}
    </TextField>
  );
}
