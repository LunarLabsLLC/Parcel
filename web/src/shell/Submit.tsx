import { Button } from "@parcel/ui";
export function Submit({
  close,
  action,
  pending,
  disabled,
}: {
  close: () => void;
  action: string;
  pending?: boolean;
  disabled?: boolean;
}) {
  return (
    <div className="actions">
      <Button isDisabled={pending} onPress={close}>
        Cancel
      </Button>
      <Button type="submit" variant="primary" pending={pending} isDisabled={disabled}>
        {action}
      </Button>
    </div>
  );
}
