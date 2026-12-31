import { mergeProps, useContextMenu, useKeyboard } from "react-aria";
import { Button } from "../controls/Button";
import { Check } from "../controls/Fields";
import { ActionMenu, type Action } from "../layout/Layers";
import {
  Virtualizer,
  TableLayout,
  Popover,
  Cell,
  Column,
  Row,
  Table as AriaTable,
  TableBody,
  TableHeader,
  type Selection,
} from "react-aria-components";
import { useReactTable, getCoreRowModel, getSortedRowModel, type SortingState } from "@tanstack/react-table";
import { useLayoutEffect, useRef, useState, type ReactNode } from "react";
import { Icon } from "../icons";
import s from "./Table.module.css";

type Field<T> = {
  label: string;
  render: (row: T) => ReactNode;
  sort?: (row: T) => string | number;
  hide?: "phone" | "tablet" | "desktop";
  width?: string;
  numeric?: boolean;
};
type Props<T> = {
  label: string;
  rows: T[];
  id: (item: T) => string;
  columns: Field<T>[];
  initialSort?: SortingState;
  rowHeader?: string;
  rowName?: (item: T) => string;
  open?: (item: T) => void;
  selection?: Set<string>;
  select?: (value: Set<string>) => void;
  disabled?: string[];
  empty?: ReactNode;
  virtual?: boolean;
  pending?: (item: T) => boolean;
  actions?: (item: T) => (Action | false)[];
};
export function Table<T>({
  label,
  rows,
  id,
  columns,
  open,
  initialSort,
  rowHeader,
  rowName,
  selection,
  select,
  disabled,
  empty,
  virtual,
  actions,
  pending,
}: Props<T>) {
  const probe = useRef<HTMLDivElement>(null);
  const anchor = useRef<Element | null>(null);
  const [menu, setMenu] = useState<{ item: T; rect: DOMRect }>();
  const [size, measure] = useState({ rowHeight: 36, headingHeight: 32, width: 1024, rem: 16 });
  useLayoutEffect(() => {
    const el = probe.current;
    if (!el) return;
    const observer = new ResizeObserver(() =>
      measure({
        rowHeight: el.offsetHeight,
        headingHeight: el.firstElementChild!.getBoundingClientRect().height,
        width: el.parentElement!.clientWidth,
        rem: Number.parseFloat(getComputedStyle(document.documentElement).fontSize),
      }),
    );
    observer.observe(el);
    return () => observer.disconnect();
  }, []);
  const { keyboardProps } = useKeyboard({
    onKeyDown(e) {
      if (!actions || e.key !== "F10" || !e.shiftKey) {
        e.continuePropagation();
        return;
      }
      const row = (e.target as HTMLElement).closest<HTMLElement>('[role="row"][data-key]');
      const item = rows.find((r) => id(r) === row?.dataset.key);
      if (!row || !item || !actions(item).some(Boolean)) return;
      e.preventDefault();
      const trigger = row.querySelector('[role="gridcell"]:last-child button') ?? row;
      anchor.current = trigger;
      setMenu({ item, rect: trigger.getBoundingClientRect() });
    },
  });
  const { contextMenuProps } = useContextMenu({
    onContextMenu: (e) => {
      const r = e.target.getBoundingClientRect();
      const row = (
        document.elementFromPoint(r.x + e.x, r.y + e.y) ?? document.activeElement
      )?.closest<HTMLElement>('[role="row"][data-key]');
      if (!row || !actions) return;
      const item = rows.find((r) => id(r) === row.dataset.key);
      if (!item || !actions(item).some(Boolean)) return;
      if (!selection?.has(id(item)) && !disabled?.includes(id(item))) select?.(new Set([id(item)]));
      anchor.current = row;
      setMenu({ item, rect: new DOMRect(r.left + e.x, r.top + e.y, 1, 1) });
    },
  });
  if (virtual)
    columns = columns.filter((c) =>
      c.hide === "desktop"
        ? size.width >= 80 * size.rem
        : c.hide === "tablet"
          ? size.width >= 60 * size.rem
          : c.hide === "phone"
            ? size.width >= 42.5 * size.rem
            : true,
    );
  const [sorting, setSort] = useState<SortingState>(initialSort ?? []);
  const table = useReactTable({
    data: rows,
    columns: columns.map((c) => ({ id: c.label, accessorFn: c.sort })),
    getRowId: id,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    state: { sorting },
  });
  const sorted = table.getRowModel().rows;
  const choose = (keys: Selection) =>
    select?.(
      new Set(keys === "all" ? rows.map(id).filter((k) => !disabled?.includes(k)) : [...keys].map(String)),
    );
  const selectable = !!select;
  const narrow = size.width < 42.5 * size.rem;
  const grid = (
    <AriaTable
      selectionBehavior="replace"
      aria-label={label}
      className={s.table}
      data-virtual={virtual || undefined}
      selectionMode={selectable ? "multiple" : "none"}
      selectedKeys={selection}
      onSelectionChange={choose}
      disabledKeys={disabled}
      disabledBehavior="selection"
      onRowAction={open ? (key) => open(table.getRow(String(key)).original) : undefined}
      sortDescriptor={
        sorting.length
          ? { column: sorting[0].id, direction: sorting[0].desc ? "descending" : "ascending" }
          : undefined
      }
      onSortChange={(d) => setSort([{ id: String(d.column), desc: d.direction === "descending" }])}
    >
      <TableHeader>
        {selectable && (
          <Column
            minWidth={virtual ? 2.5 * size.rem : undefined}
            width={virtual ? (narrow ? 2.75 : 3.25) * size.rem : undefined}
            className={s.selection}
          >
            <Check slot="selection" />
          </Column>
        )}
        {columns.map((c, i) => (
          <Column
            key={c.label}
            id={c.label}
            isRowHeader={rowHeader ? c.label === rowHeader : i === 0}
            allowsSorting={!!c.sort}
            data-hide={c.hide}
            data-number={c.numeric}
            width={
              virtual && c.width
                ? (narrow && c.numeric ? 5.25 : Number.parseFloat(c.width)) * size.rem
                : undefined
            }
            style={virtual ? undefined : { width: c.width }}
          >
            {({ sortDirection }) => (
              <span>
                {c.label === "Actions" ? <span className="sr">Actions</span> : c.label}
                {sortDirection && <Icon name={sortDirection === "ascending" ? "arrow-up3" : "arrow-down4"} />}
              </span>
            )}
          </Column>
        ))}
        {actions && (
          <Column
            id="actions"
            style={virtual ? undefined : { width: "4rem" }}
            minWidth={2.5 * size.rem}
            width={(narrow ? 2.75 : 3.75) * size.rem}
          >
            <span className="sr">Actions</span>
          </Column>
        )}
      </TableHeader>
      <TableBody renderEmptyState={() => empty}>
        {sorted.map(({ id: key, original }) => (
          <Row key={key} id={key} textValue={rowName?.(original) ?? key}>
            {selectable && (
              <Cell className={s.selection}>{!disabled?.includes(key) && <Check slot="selection" />}</Cell>
            )}
            {columns.map((c) => (
              <Cell key={c.label} data-hide={c.hide} data-number={c.numeric}>
                {c.render(original)}
              </Cell>
            ))}
            {actions && (
              <Cell>
                {actions(original).some(Boolean) && (
                  <Button
                    icon="3-dots-more"
                    size="sm"
                    variant="quiet"
                    pending={pending?.(original)}
                    tip={"Actions for " + (rowName?.(original) ?? key)}
                    onPress={(e) => {
                      anchor.current = e.target;
                      setMenu({ item: original, rect: e.target.getBoundingClientRect() });
                    }}
                  />
                )}
              </Cell>
            )}
          </Row>
        ))}
      </TableBody>
    </AriaTable>
  );
  if (!virtual && !actions) return grid;
  return (
    <div
      className={virtual ? s.viewport : undefined}
      {...mergeProps(keyboardProps, matchMedia("(pointer:coarse)").matches ? {} : contextMenuProps)}
    >
      {virtual ? (
        <>
          <div className={s.probe} ref={probe}>
            <div />
          </div>
          <Virtualizer
            layout={TableLayout}
            layoutOptions={{ rowHeight: size.rowHeight, headingHeight: size.headingHeight }}
          >
            {grid}
          </Virtualizer>
        </>
      ) : (
        grid
      )}
      {menu && actions && (
        <Popover
          isOpen
          onOpenChange={(v) => {
            if (!v) setMenu(undefined);
          }}
          triggerRef={anchor}
          getTargetRect={() => menu.rect}
          placement="bottom end"
          className="popup"
        >
          <ActionMenu
            label="Actions"
            close={() => setMenu(undefined)}
            actions={actions(menu.item).filter((a): a is Action => !!a)}
          />
        </Popover>
      )}
    </div>
  );
}
