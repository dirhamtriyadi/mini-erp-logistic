"use client";
import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import type { VehicleType, Visit } from "@/lib/api";
export default function VehicleTypeForm({
  visit,
  types,
  disabled,
  submit,
}: {
  visit: Visit;
  types: VehicleType[];
  disabled: boolean;
  submit: (
    action: string,
    body: Record<string, unknown>,
    method?: string,
  ) => Promise<boolean>;
}) {
  const [selected, setSelected] = useState(String(visit.vehicle_type_id ?? ""));
  const valid = types.some((t) => String(t.id) === selected);
  return (
    <Card>
      <CardHeader>
        <CardTitle>Tipe mobil</CardTitle>
      </CardHeader>
      <CardContent>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (valid)
              void submit(
                "vehicle-type",
                { vehicle_type_id: Number(selected) },
                "PUT",
              );
          }}
        >
          <fieldset className="grid gap-4" disabled={disabled}>
            <label>
              Tipe mobil
              <select
                value={valid ? selected : ""}
                onChange={(e) => setSelected(e.target.value)}
              >
                <option value="">Pilih tipe mobil</option>
                {types.map((t) => (
                  <option key={t.id} value={t.id}>
                    {t.name}
                  </option>
                ))}
              </select>
            </label>
            {!types.length && (
              <p className="text-sm text-muted-foreground">
                Tidak ada tipe mobil aktif tersedia. Periksa master tipe mobil
                atau perbarui daftar.
              </p>
            )}
            <Button disabled={!valid}>Simpan tipe mobil</Button>
          </fieldset>
        </form>
      </CardContent>
    </Card>
  );
}
