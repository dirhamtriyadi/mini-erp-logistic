"use client";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import type { Visit } from "@/lib/api";
import { weightDifferenceText } from "./weight-comparison";
import type { Item } from "./catalog";
export function amount(value: string) {
  const raw = value.trim().replace(",", ".");
  const n = Number(raw);
  return /^\d+(\.\d{1,3})?$/.test(raw) &&
    Number.isFinite(n) &&
    n > 0 &&
    n < 1e11
    ? n
    : null;
}
type Kind = "load" | "revise" | "weigh";
type Props = {
  kind: Kind;
  visit: Visit;
  items: Item[];
  disabled: boolean;
  submit: (
    action: string,
    body: Record<string, unknown>,
    method?: string,
  ) => Promise<boolean>;
};
export default function OperationForm({
  kind,
  visit,
  items,
  disabled,
  submit,
}: Props) {
  const schema = z
    .object({
      item: z.string(),
      qty: z.string(),
      load: z.string(),
      reason: z.string().trim().max(500),
      empty: z.string(),
      loaded: z.string(),
    })
    .superRefine((v, ctx) => {
      const error = (key: string, message: string) =>
        ctx.addIssue({ code: "custom", path: [key], message });
      if (kind !== "weigh" && amount(v.qty) === null)
        error("qty", "Qty positif, maksimal 3 desimal, kurang dari 100 miliar");
      if (kind === "load" && !items.some((i) => String(i.id) === v.item))
        error("item", "Pilih barang");
      if (kind === "revise") {
        if (!visit.loads?.some((l) => String(l.id) === v.load))
          error("load", "Pilih muatan");
        if (v.reason.length < 3) error("reason", "Alasan minimal 3 karakter");
      }
      if (kind === "weigh") {
        const empty = amount(v.empty);
        const loaded = amount(v.loaded);
        if (empty === null)
          error("empty", "Berat kosong positif, maksimal 3 desimal");
        if (loaded === null || (empty !== null && loaded <= empty))
          error(
            "loaded",
            "Berat isi harus lebih besar dari kosong, maksimal 3 desimal",
          );
      }
    });
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      item: "",
      qty: "",
      load: "",
      reason: "",
      empty: "",
      loaded: "",
    },
  });
  const [item, empty, loaded, load] = useWatch({
    control: form.control,
    name: ["item", "empty", "loaded", "load"],
  });
  const a = amount(empty);
  const b = amount(loaded);
  const error = (key: keyof z.infer<typeof schema>) => (
    <span className="text-sm text-destructive">
      {form.formState.errors[key]?.message}
    </span>
  );
  return (
    <Card>
      <CardHeader>
        <CardTitle>
          {kind === "load"
            ? "Tambah muatan"
            : kind === "revise"
              ? "Revisi qty"
              : "Penimbangan"}
        </CardTitle>
      </CardHeader>
      <CardContent>
        <form
          onSubmit={form.handleSubmit(async (values) => {
            const success =
              kind === "load"
                ? await submit("loads", {
                    item_id: Number(values.item),
                    qty: amount(values.qty),
                  })
                : kind === "revise"
                  ? await submit(
                      `loads/${values.load}`,
                      { qty: amount(values.qty), reason: values.reason },
                      "PATCH",
                    )
                  : await submit("weigh", {
                      empty_weight: amount(values.empty),
                      loaded_weight: amount(values.loaded),
                    });
            if (success) form.reset();
          })}
        >
          <fieldset
            className="grid gap-4"
            disabled={disabled || form.formState.isSubmitting}
          >
            {kind === "load" && (
              <>
                <label>
                  Barang
                  <select {...form.register("item")}>
                    <option value="">Pilih barang</option>
                    {items.map((i) => (
                      <option key={i.id} value={i.id}>
                        {i.code} · {i.name}
                      </option>
                    ))}
                  </select>
                  {error("item")}
                </label>
                <p>
                  Satuan otomatis:{" "}
                  <strong>
                    {items.find((i) => String(i.id) === item)?.unit ?? "—"}
                  </strong>
                </p>
                {!items.length && (
                  <p className="text-sm text-muted-foreground">
                    Tidak ada barang aktif tersedia. Periksa master barang atau
                    perbarui daftar.
                  </p>
                )}
              </>
            )}
            {kind === "revise" && (
              <>
                <label>
                  Muatan
                  <select {...form.register("load")}>
                    <option value="">Pilih muatan</option>
                    {visit.loads?.map((l) => (
                      <option key={l.id} value={l.id}>
                        {l.item.name} · {l.qty} {l.unit}
                      </option>
                    ))}
                  </select>
                  {error("load")}
                </label>
                <p>
                  Qty saat ini:{" "}
                  {visit.loads?.find((l) => String(l.id) === load)?.qty ?? "—"}
                </p>
                {visit.weight_comparison?.expected_net_weight != null && (
                  <p aria-live="polite">
                    Netto seharusnya:{" "}
                    {visit.weight_comparison.expected_net_weight} kg.{" "}
                    {a !== null && b !== null && b > a
                      ? weightDifferenceText(
                          Math.round(
                            (b -
                              a -
                              visit.weight_comparison.expected_net_weight) *
                              1000,
                          ) / 1000,
                        )
                      : "Isi berat untuk melihat selisih."}
                  </p>
                )}
              </>
            )}
            {kind !== "weigh" && (
              <label>
                {kind === "load" ? "Qty" : "Qty baru"}
                <Input inputMode="decimal" {...form.register("qty")} />
                {error("qty")}
              </label>
            )}
            {kind === "revise" && (
              <label>
                Alasan revisi
                <Input {...form.register("reason")} />
                {error("reason")}
              </label>
            )}
            {kind === "weigh" && (
              <>
                <label>
                  Berat kosong (kg)
                  <Input inputMode="decimal" {...form.register("empty")} />
                  {error("empty")}
                </label>
                <label>
                  Berat isi (kg)
                  <Input inputMode="decimal" {...form.register("loaded")} />
                  {error("loaded")}
                </label>
                <p
                  className="rounded-lg bg-muted p-4 text-xl font-semibold"
                  aria-live="polite"
                >
                  Netto:{" "}
                  {a !== null && b !== null && b > a
                    ? `${Math.round((b - a) * 1000) / 1000} kg`
                    : "—"}
                </p>
                {visit.weight_comparison?.expected_net_weight != null && (
                  <p aria-live="polite">
                    Netto seharusnya:{" "}
                    {visit.weight_comparison.expected_net_weight} kg.{" "}
                    {a !== null && b !== null && b > a
                      ? weightDifferenceText(
                          Math.round(
                            (b -
                              a -
                              visit.weight_comparison.expected_net_weight) *
                              1000,
                          ) / 1000,
                        )
                      : "Isi berat untuk melihat selisih."}
                  </p>
                )}
              </>
            )}
            <Button>
              {kind === "load"
                ? "Simpan muatan"
                : kind === "revise"
                  ? "Simpan revisi"
                  : "Simpan timbang"}
            </Button>
          </fieldset>
        </form>
      </CardContent>
    </Card>
  );
}
