"use client";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api } from "@/lib/api";
import ResourcePage from "@/features/access/resource-page";
import { FormError } from "@/features/access/form-parts";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";

type Kind = "items" | "expeditions" | "vehicle-types";
const names = {
  items: "Barang",
  expeditions: "Ekspedisi",
  "vehicle-types": "Tipe mobil",
};
type RecordData = {
  id: number;
  name: string;
  code?: string;
  unit?: string;
  unit_weight_kg?: number | null;
  active?: boolean;
  address?: string;
  phone?: string;
};
const schema = z.object({
  name: z.string().trim().min(1, "Nama wajib diisi").max(100),
  code: z.string().trim().max(30),
  unit: z.string().trim().max(30),
  active: z.boolean(),
  unit_weight_kg: z.string().trim(),
  address: z.string().trim().max(500),
  phone: z.string().trim().max(30),
});
function CatalogForm({
  kind,
  row,
  saved,
}: {
  kind: Kind;
  row: RecordData | null;
  saved: () => void;
}) {
  const [error, setError] = useState("");
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(
      schema.superRefine((v, ctx) => {
        if (
          kind === "items" &&
          (!/^\d+(?:[.,]\d{1,3})?$/.test(v.unit_weight_kg) ||
            Number(v.unit_weight_kg.replace(",", ".")) <= 0 ||
            Number(v.unit_weight_kg.replace(",", ".")) >= 1e11)
        )
          ctx.addIssue({
            code: "custom",
            path: ["unit_weight_kg"],
            message: "Isi berat positif dalam kg, maksimal 3 desimal",
          });
        if (kind === "items")
          for (const key of ["code", "unit"] as const)
            if (!v[key])
              ctx.addIssue({
                code: "custom",
                path: [key],
                message: "Wajib diisi",
              });
      }),
    ),
    defaultValues: {
      name: row?.name ?? "",
      code: row?.code ?? "",
      unit: row?.unit ?? "",
      active: row?.active ?? true,
      unit_weight_kg: row?.unit_weight_kg?.toString() ?? "",
      address: row?.address ?? "",
      phone: row?.phone ?? "",
    },
  });
  const fields =
    kind === "items"
      ? (["code", "name", "unit", "unit_weight_kg"] as const)
      : kind === "expeditions"
        ? (["name", "address", "phone"] as const)
        : (["name"] as const);
  const labels = {
    name: "Nama",
    code: "Kode barang",
    unit: "Satuan",
    unit_weight_kg: "Berat per satuan (kg)",
    address: "Alamat",
    phone: "Telepon",
  };
  return (
    <form
      className="grid max-w-2xl gap-4"
      onSubmit={form.handleSubmit(async (values) => {
        setError("");
        try {
          const body =
            kind === "items"
              ? {
                  code: values.code,
                  name: values.name,
                  unit: values.unit,
                  unit_weight_kg: Number(
                    values.unit_weight_kg.replace(",", "."),
                  ),
                  ...(row ? { active: values.active } : {}),
                }
              : kind === "expeditions"
                ? {
                    name: values.name,
                    address: values.address,
                    phone: values.phone,
                  }
                : {
                    name: values.name,
                    ...(row ? { active: values.active } : {}),
                  };
          await api(
            `/admin/${kind}${row ? `/${row.id}` : ""}`,
            body,
            row ? "PATCH" : "POST",
          );
          saved();
        } catch (e) {
          setError((e as Error).message);
        }
      })}
    >
      <FormError message={error} />
      {fields.map((field) => (
        <label key={field}>
          {labels[field]}
          <Input
            aria-label={labels[field]}
            inputMode={field === "unit_weight_kg" ? "decimal" : undefined}
            {...form.register(field)}
          />
          <span className="text-sm text-destructive">
            {form.formState.errors[field]?.message}
          </span>
        </label>
      ))}
      {kind === "items" && (
        <p className="text-sm text-muted-foreground">
          Contoh: satuan Karton dengan berat 12,5 berarti 12,5 kg per karton.
          Berat disimpan sebagai acuan saat muatan ditambahkan.
        </p>
      )}
      {kind !== "expeditions" && row && (
        <label className="flex items-center gap-2">
          <input type="checkbox" {...form.register("active")} />
          {names[kind]} aktif
        </label>
      )}
      <Button disabled={form.formState.isSubmitting}>
        Simpan {names[kind].toLowerCase()}
      </Button>
    </form>
  );
}
export default function CatalogPage({
  kind,
  onChange,
}: {
  kind: Kind;
  onChange: () => void;
}) {
  const item = kind === "items";
  const vehicleType = kind === "vehicle-types";
  return (
    <ResourcePage<RecordData>
      resource={kind}
      readEndpoint={`/${kind}`}
      label={names[kind]}
      onChange={onChange}
      sortFields={[
        { value: "id", label: "ID" },
        { value: "name", label: "Nama" },
        ...(item
          ? [
              { value: "code", label: "Kode" },
              { value: "unit", label: "Satuan" },
              { value: "unit_weight_kg", label: "Berat per satuan" },
            ]
          : []),
        ...(vehicleType ? [{ value: "active", label: "Status" }] : []),
      ]}
      columns={
        vehicleType
          ? [
              { label: "Nama", render: (r) => r.name },
              {
                label: "Status",
                render: (r) => (
                  <Badge variant="secondary">
                    {r.active ? "Aktif" : "Nonaktif"}
                  </Badge>
                ),
              },
            ]
          : item
            ? [
                { label: "Kode", render: (r) => r.code },
                { label: "Nama", render: (r) => r.name },
                { label: "Satuan", render: (r) => r.unit },
                {
                  label: "Berat / satuan",
                  render: (r) =>
                    r.unit_weight_kg == null
                      ? "Belum diisi"
                      : `${r.unit_weight_kg} kg / ${r.unit}`,
                },
                {
                  label: "Status",
                  render: (r) => (
                    <Badge variant="secondary">
                      {r.active ? "Aktif" : "Nonaktif"}
                    </Badge>
                  ),
                },
              ]
            : [
                { label: "Nama", render: (r) => r.name },
                { label: "Alamat", render: (r) => r.address || "—" },
                { label: "Telepon", render: (r) => r.phone || "—" },
              ]
      }
      detail={(r) => (
        <dl className="grid gap-3">
          <div>
            <dt className="text-muted-foreground">Nama</dt>
            <dd>{r.name}</dd>
          </div>
          {vehicleType ? (
            <div>
              <dt className="text-muted-foreground">Status</dt>
              <dd>{r.active ? "Aktif" : "Nonaktif"}</dd>
            </div>
          ) : item ? (
            <>
              <div>
                <dt className="text-muted-foreground">Kode · Satuan</dt>
                <dd>
                  {r.code} · {r.unit}
                </dd>
              </div>
              <div>
                <dt className="text-muted-foreground">Berat per satuan</dt>
                <dd>
                  {r.unit_weight_kg == null
                    ? "Belum diisi"
                    : `${r.unit_weight_kg} kg / ${r.unit}`}
                </dd>
                <dt className="text-muted-foreground">Status</dt>
                <dd>{r.active ? "Aktif" : "Nonaktif"}</dd>
              </div>
            </>
          ) : (
            <>
              <div>
                <dt className="text-muted-foreground">Alamat</dt>
                <dd>{r.address || "—"}</dd>
              </div>
              <div>
                <dt className="text-muted-foreground">Telepon</dt>
                <dd>{r.phone || "—"}</dd>
              </div>
            </>
          )}
        </dl>
      )}
      editor={(row, saved) => (
        <CatalogForm
          key={row?.id ?? "new"}
          kind={kind}
          row={row}
          saved={saved}
        />
      )}
      deleteDescription={
        vehicleType
          ? "Pindahkan tipe mobil ini ke Sampah? Tipe tidak tersedia untuk muatan baru. Riwayat kunjungan tetap tersimpan dan data dapat dipulihkan."
          : item
            ? "Pindahkan barang ini ke Sampah? Barang tidak tersedia untuk muatan baru. Riwayat muatan tetap tersimpan dan data dapat dipulihkan."
            : "Pindahkan ekspedisi ini ke Sampah? Ekspedisi tidak tersedia untuk pendaftaran baru. Riwayat kunjungan tetap tersimpan dan data dapat dipulihkan."
      }
    />
  );
}
