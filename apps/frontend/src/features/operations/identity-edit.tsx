"use client";
import { useEffect, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api, apiAll, type VehicleLookup, type Visit } from "@/lib/api";
import { can, type Principal } from "@/lib/access";
import { formatPlate, normalizePlate } from "@/lib/plate";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import type { Expedition } from "./catalog";
const schema = z.object({
  plate: z
    .string()
    .trim()
    .refine(
      (v) => /^[A-Z0-9]{3,12}$/.test(normalizePlate(v)),
      "Nomor polisi tidak valid",
    ),
  driver_name: z.string().trim().min(2).max(100),
  phone: z.string().trim().min(8).max(32),
  expedition_id: z.string().regex(/^[1-9]\d*$/, "Pilih ekspedisi"),
  reason: z.string().trim().min(3, "Alasan minimal 3 karakter").max(500),
});
export default function IdentityEdit({
  user,
  resource,
  id,
}: {
  user: Principal;
  resource: "vehicles" | "visits";
  id: string;
}) {
  const router = useRouter();
  const [ready, setReady] = useState(false),
    [error, setError] = useState(""),
    [expeditions, setExpeditions] = useState<Expedition[]>([]),
    [search, setSearch] = useState("");
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      plate: "",
      driver_name: "",
      phone: "",
      expedition_id: "",
      reason: "",
    },
  });
  const allowed = can(user, resource + ".update");
  const back = `/admin/${resource === "visits" ? "operations" : "vehicles"}/${id}`;
  useEffect(() => {
    if (!allowed) return;
    let live = true;
    Promise.all([
      api<VehicleLookup | Visit>(`/${resource}/${id}`),
      apiAll<Expedition>("/expeditions"),
    ])
      .then(([data, exps]) => {
        if (!live) return;
        const v = data as Visit;
        const car = (data as VehicleLookup).vehicle;
        const row =
          resource === "vehicles"
            ? car
            : {
                plate: v.vehicle.plate,
                driver_name: v.driver_name,
                phone: v.phone,
                expedition_id: v.expedition.id,
              };
        form.reset({
          plate: formatPlate(row.plate),
          driver_name: row.driver_name,
          phone: row.phone,
          expedition_id: String(row.expedition_id),
          reason: "",
        });
        setExpeditions(exps);
        setReady(true);
      })
      .catch((e) => {
        if (live) setError(e.message);
      });
    return () => {
      live = false;
    };
  }, [allowed, resource, id, form]);
  const selected = useWatch({ control: form.control, name: "expedition_id" });
  if (!allowed) return <p>Tidak memiliki izin edit data ini.</p>;
  return (
    <div className="space-y-4">
      <Button asChild variant="outline">
        <Link href={back}>Kembali</Link>
      </Button>
      <Card>
        <CardHeader>
          <CardTitle>
            Edit{" "}
            {resource === "vehicles" ? "kendaraan" : "identitas operasional"}
          </CardTitle>
          <p className="text-sm text-muted-foreground">
            {resource === "vehicles"
              ? "QR tetap sama. Perubahan profil tidak menimpa identitas pada transaksi lama."
              : "Koreksi berlaku pada transaksi ini. Status proses, muatan, timbang, dan waktu gerbang mengikuti alur operasional."}
          </p>
        </CardHeader>
        <CardContent>
          {error && (
            <p role="alert" className="text-destructive">
              {error}
            </p>
          )}
          <form
            className="grid max-w-xl gap-4"
            onSubmit={form.handleSubmit(async (values) => {
              setError("");
              try {
                await api(
                  `/${resource}/${id}`,
                  {
                    ...values,
                    plate: normalizePlate(values.plate),
                    expedition_id: Number(values.expedition_id),
                  },
                  "PATCH",
                );
                router.push(back);
              } catch (e) {
                setError((e as Error).message);
              }
            })}
          >
            <fieldset
              disabled={!ready || form.formState.isSubmitting}
              className="grid gap-4"
            >
              {(
                [
                  ["plate", "Nomor polisi"],
                  ["driver_name", "Nama supir"],
                  ["phone", "Nomor telepon"],
                ] as const
              ).map(([key, label]) => (
                <label key={key}>
                  {label}
                  <Input
                    {...form.register(key)}
                    onBlur={(e) => {
                      void form.register(key).onBlur(e);
                      if (key === "plate")
                        form.setValue("plate", formatPlate(e.target.value));
                    }}
                  />
                  <span className="text-destructive">
                    {form.formState.errors[key]?.message}
                  </span>
                </label>
              ))}
              <label>
                Cari ekspedisi
                <Input
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  placeholder="Cari dari seluruh ekspedisi…"
                />
              </label>
              <label>
                Ekspedisi
                <select
                  aria-label="Ekspedisi"
                  className="w-full rounded-md border bg-background p-2"
                  {...form.register("expedition_id")}
                >
                  <option value="">Pilih ekspedisi</option>
                  {expeditions
                    .filter(
                      (e) =>
                        String(e.id) === selected ||
                        e.name.toLowerCase().includes(search.toLowerCase()),
                    )
                    .map((e) => (
                      <option value={e.id} key={e.id}>
                        {e.name}
                      </option>
                    ))}
                </select>
                <span className="text-destructive">
                  {form.formState.errors.expedition_id?.message}
                </span>
              </label>
              <label>
                Alasan perubahan
                <Input {...form.register("reason")} />
                <span className="text-destructive">
                  {form.formState.errors.reason?.message}
                </span>
              </label>
              <Button type="submit">
                {form.formState.isSubmitting
                  ? "Menyimpan…"
                  : "Simpan perubahan"}
              </Button>
            </fieldset>
          </form>
        </CardContent>
      </Card>
    </div>
  );
}
