"use client";
import { useId, useRef, useState } from "react";
import { Popover } from "radix-ui";
import { Check, ChevronsUpDown, Search, X } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export function SearchMultiSelect({
  label,
  options,
  selected,
  change,
  disabled = false,
}: {
  label: string;
  options: { id: number; label: string }[];
  selected: number[];
  change: (ids: number[]) => void;
  disabled?: boolean;
}) {
  const id = useId();
  const input = useRef<HTMLInputElement>(null);
  const [open, setOpen] = useState(false);
  const [search, setSearch] = useState("");
  const [active, setActive] = useState(0);
  const filtered = options.filter((o) =>
    o.label.toLocaleLowerCase().includes(search.toLocaleLowerCase()),
  );
  const toggle = (value: number) =>
    change(
      selected.includes(value)
        ? selected.filter((v) => v !== value)
        : [...selected, value],
    );
  const focusOption = (index: number) => {
    setActive(index);
    document
      .getElementById(`${id}-${filtered[index]?.id}`)
      ?.scrollIntoView({ block: "nearest" });
  };
  return (
    <div className="min-w-0 space-y-2">
      <p id={`${id}-label`} className="text-sm font-medium">
        {label}
      </p>
      <Popover.Root
        open={open}
        onOpenChange={(value) => {
          setOpen(value);
          setSearch("");
          setActive(0);
        }}
      >
        <Popover.Trigger asChild>
          <Button
            type="button"
            variant="outline"
            disabled={disabled}
            aria-labelledby={`${id}-label ${id}-value`}
            className="h-auto min-h-11 w-full justify-between gap-2 text-left font-normal"
          >
            <span id={`${id}-value`}>
              {selected.length
                ? `${selected.length} dipilih dari ${options.length} pilihan`
                : "Cari dan pilih…"}
            </span>
            <ChevronsUpDown className="size-4 shrink-0 text-muted-foreground" />
          </Button>
        </Popover.Trigger>
        <Popover.Portal>
          <Popover.Content
            align="start"
            sideOffset={5}
            className="z-50 w-[var(--radix-popover-trigger-width)] min-w-64 max-w-[calc(100vw-2rem)] rounded-xl border bg-popover p-2 text-popover-foreground shadow-lg"
            onOpenAutoFocus={(e) => {
              e.preventDefault();
              input.current?.focus();
            }}
          >
            <div className="relative">
              <Search className="absolute top-3 left-3 size-4 text-muted-foreground" />
              <Input
                ref={input}
                className="pl-9"
                placeholder="Ketik untuk mencari…"
                role="combobox"
                aria-label={`Cari ${label}`}
                aria-expanded={open}
                aria-controls={`${id}-list`}
                aria-autocomplete="list"
                aria-activedescendant={
                  filtered[active] ? `${id}-${filtered[active].id}` : undefined
                }
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setActive(0);
                }}
                onKeyDown={(e) => {
                  if (e.key === "ArrowDown") {
                    e.preventDefault();
                    focusOption(Math.min(active + 1, filtered.length - 1));
                  }
                  if (e.key === "ArrowUp") {
                    e.preventDefault();
                    focusOption(Math.max(0, active - 1));
                  }
                  if (e.key === "Enter") {
                    e.preventDefault();
                    if (filtered[active]) toggle(filtered[active].id);
                  }
                }}
              />
            </div>
            <ul
              id={`${id}-list`}
              role="listbox"
              aria-label={label}
              aria-multiselectable="true"
              className="mt-2 max-h-64 overflow-y-auto"
            >
              {filtered.map((o, index) => (
                <li
                  key={o.id}
                  id={`${id}-${o.id}`}
                  role="option"
                  aria-selected={selected.includes(o.id)}
                  className={`flex cursor-pointer items-start gap-2 rounded-md px-2 py-2.5 text-sm ${active === index ? "bg-accent text-accent-foreground" : ""}`}
                  onMouseEnter={() => setActive(index)}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => toggle(o.id)}
                >
                  <Check
                    aria-hidden="true"
                    className={`mt-0.5 size-4 shrink-0 ${selected.includes(o.id) ? "opacity-100" : "opacity-0"}`}
                  />
                  <span className="break-words">{o.label}</span>
                </li>
              ))}
            </ul>
            {filtered.length === 0 && (
              <p
                role="status"
                className="p-4 text-center text-sm text-muted-foreground"
              >
                Tidak ada pilihan yang cocok.
              </p>
            )}
            <div className="mt-2 flex items-center justify-between border-t pt-2 text-xs text-muted-foreground">
              <span>
                {filtered.length} dari {options.length} pilihan
              </span>
              <Button
                type="button"
                size="sm"
                variant="ghost"
                onClick={() => setOpen(false)}
              >
                Selesai
              </Button>
            </div>
          </Popover.Content>
        </Popover.Portal>
      </Popover.Root>
      {selected.length > 0 && (
        <div
          className="flex max-h-40 flex-wrap gap-2 overflow-y-auto rounded-lg bg-muted/30 p-2"
          aria-label={`${label} terpilih`}
        >
          {selected.map((value) => (
            <span
              key={value}
              className="inline-flex max-w-full items-center gap-1 rounded-md border bg-background py-1 pl-2 text-xs"
            >
              <span className="break-words">
                {options.find((o) => o.id === value)?.label ?? `ID ${value}`}
              </span>
              <button
                type="button"
                disabled={disabled}
                aria-label={`Hapus pilihan ${options.find((o) => o.id === value)?.label ?? value}`}
                className="shrink-0 rounded p-1 hover:bg-accent focus-visible:outline-2"
                onClick={() => toggle(value)}
              >
                <X className="size-3" />
              </button>
            </span>
          ))}
        </div>
      )}
    </div>
  );
}
