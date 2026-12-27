import { useCallback, useState, type DragEvent } from "react";
import {
  Actions,
  Check,
  GridLayout,
  Virtualizer,
  Size,
  GridList,
  GridListItem,
  Name,
  Tile,
  bytes,
  useMedia,
  type Action,
} from "@parcel/ui";
import type { Stored } from "../../api/client";
import type { Destination } from "../../transfers/upload";
import { fileTile, hasStatus, ObjectState } from "../object/State";
import { usePreview } from "../preview/media";
import s from "./Grid.module.css";

export type Row = { key: string; item?: Stored };
type Props = {
  rows: Row[];
  moderated: boolean;
  path: Destination["path"];
  prefix: string;
  selected: Set<string>;
  choose?: (keys: Set<string>) => void;
  open: (row: Row) => void;
  actions: (row: Row) => (Action | false)[];
  dropTarget: (key: string) => { onDragOver: (event: DragEvent) => void; onDrop: (event: DragEvent) => void };
};
function Thumb({ item, path }: { item: Stored; path: Props["path"] }) {
  const [visible, show] = useState(false);
  const observe = useCallback((element: HTMLDivElement | null) => {
    if (!element) return;
    const observer = new IntersectionObserver(([entry]) => show(entry.isIntersecting));
    observer.observe(element);
    return () => observer.disconnect();
  }, []);
  const { src } = usePreview(path, item, visible);
  const [failed, fail] = useState(false);
  return (
    <div className={s.thumbnail} ref={observe}>
      {src && !failed ? (
        <img loading="lazy" alt="" src={src} onError={() => fail(true)} />
      ) : (
        fileTile(item, "xl")
      )}
    </div>
  );
}
export function Grid({ rows, moderated, path, prefix, selected, choose, open, actions, dropTarget }: Props) {
  const rem = Number.parseFloat(getComputedStyle(document.documentElement).fontSize);
  const narrow = useMedia("(width < 23rem)");
  return (
    <div className={s.gallery}>
      <Virtualizer
        layout={GridLayout}
        layoutOptions={{
          minItemSize: new Size((narrow ? 8.5 : 10) * rem, (moderated ? 16 : 14.5) * rem),
          minSpace: new Size(0.75 * rem, 0.75 * rem),
        }}
      >
        <GridList
          aria-label="Objects"
          layout="grid"
          className={s.grid}
          selectionBehavior="replace"
          selectionMode={choose ? "multiple" : "none"}
          selectedKeys={selected}
          disabledBehavior="selection"
          disabledKeys={rows.filter((r) => !r.item).map((r) => r.key)}
          onSelectionChange={(keys) =>
            choose?.(
              new Set(keys === "all" ? rows.filter((r) => r.item).map((r) => r.key) : [...keys].map(String)),
            )
          }
        >
          {rows.map((row) => (
            <GridListItem
              key={row.key}
              id={row.key}
              className={s.card}
              textValue={row.key}
              onAction={() => open(row)}
            >
              {row.item &&
              row.item.moderation_state !== "quarantined" &&
              row.item.content_type.startsWith("image/") &&
              row.item.size <= 16 * 1024 ** 2 ? (
                <Thumb key={row.item.etag} item={row.item} path={path} />
              ) : (
                <div className={s.thumbnail} {...(!row.item && dropTarget(row.key))}>
                  {row.item ? fileTile(row.item, "xl") : <Tile icon="folder-2" size="xl" />}
                </div>
              )}
              <Name code value={row.key.slice(prefix.length) || row.key} />
              <div className="row tight">
                {choose && row.item && <Check slot="selection" aria-label={"Select " + row.key} />}
                <small className="grow">{row.item ? bytes(row.item.size) : "Folder"}</small>
                <Actions label={"Actions for " + row.key} items={actions(row)} />
              </div>
              {row.item && hasStatus(row.item) && (
                <div>
                  <ObjectState item={row.item} />
                </div>
              )}
            </GridListItem>
          ))}
        </GridList>
      </Virtualizer>
    </div>
  );
}
