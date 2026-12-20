"use client";
import { formatPlate, normalizePlate } from "@/lib/plate";
import { useEffect, useState } from "react";
import { useRouter } from "next/navigation";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api, apiAll, type VehicleIdentity } from "@/lib/api";
import { can, type Principal } from "@/lib/access";
import type { Expedition } from "./catalog";
import { FormError } from "@/features/access/form-parts";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
const schema = z.object({
  phone: z.string().trim().min(8, "Nomor kontak wajib diisi").max(32),
  plate: z
    .string()
    .trim()
    .min(3)
    .max(16)
    .refine(
      (v) => /^[A-Z0-9]{3,12}$/.test(normalizePlate(v)),
      "Nomor polisi harus 3–12 huruf/angka",
    ),
  driver_name: z.string().trim().min(2).max(100),
  expedition_id: z.string().regex(/^[1-9]\d*$/, "Pilih ekspedisi"),
});
export default function Registration({ user }: { user: Principal }) {
  const router = useRouter();
  const [expeditions, setExpeditions] = useState<Expedition[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [version, setVersion] = useState(0);
  const permitted =
    can(user, "vehicles.manage") ||
    (can(user, "visits.create") && !!user.phone);
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      plate: "",
      driver_name: "",
      expedition_id: "",
      phone: user.phone || "",
    },
  });
  useEffect(() => {
    if (!permitted) return;
    let live = true;
    apiAll<Expedition>("/expeditions")
      .then((data) => {
        if (live) {
          setExpeditions(data);
          setError("");
        }
      })
      .catch((e) => {
        if (live) setError(e.message);
      })
      .finally(() => {
        if (live) setLoading(false);
      });
    return () => {
      live = false;
    };
  }, [permitted, version]);
  if (!permitted)
    return (
      <p>
        Registrasi membutuhkan akses daftar kunjungan dan nomor kontak supir.
      </p>
    );
  return (
    <Card className="max-w-2xl">
      <CardHeader>
        <CardTitle>Registrasi kendaraan</CardTitle>
        <p className="text-sm text-muted-foreground">
          QR tetap untuk kendaraan ini. Antrian dibuat saat satpam mengonfirmasi
          masuk.
        </p>
      </CardHeader>
      <CardContent>
        <form
          className="grid gap-4"
          onSubmit={form.handleSubmit(async (values) => {
            setError("");
            try {
              const visit = await api<VehicleIdentity>("/vehicles", {
                ...values,
                plate: normalizePlate(values.plate),
                expedition_id: Number(values.expedition_id),
              });
              router.push(`/admin/vehicles/${visit.qr_code}`);
            } catch (e) {
              setError((e as Error).message);
            }
          })}
        >
          <FormError message={error} />
          <label>
            Nomor polisi
            <Input
              {...form.register("plate", {
                onBlur: () =>
                  form.setValue("plate", formatPlate(form.getValues("plate"))),
              })}
              placeholder="AA-1234-BCD"
            />
            <span className="text-destructive">
              {form.formState.errors.plate?.message}
            </span>
          </label>
          <label>
            Nomor kontak supir
            <Input
              {...form.register("phone")}
              readOnly={!!user.driver_session_id}
              inputMode="tel"
            />
            <span className="text-destructive">
              {form.formState.errors.phone?.message}
            </span>
          </label>
          <label>
            Nama supir
            <Input {...form.register("driver_name")} />
            <span className="text-destructive">
              {form.formState.errors.driver_name?.message}
            </span>
          </label>
          <label>
            Ekspedisi
            <select
              aria-label="Ekspedisi"
              {...form.register("expedition_id")}
              disabled={loading}
            >
              <option value="">Pilih ekspedisi</option>
              {expeditions.map((e) => (
                <option key={e.id} value={e.id}>
                  {e.name}
                </option>
              ))}
            </select>
            <span className="text-destructive">
              {form.formState.errors.expedition_id?.message}
            </span>
          </label>
          {!loading && !expeditions.length && (
            <p>
              Belum ada ekspedisi. Minta administrator menambahkan master
              ekspedisi.
            </p>
          )}
          <Button
            type="button"
            variant="outline"
            disabled={form.formState.isSubmitting}
            onClick={() => {
              setLoading(true);
              setVersion((v) => v + 1);
            }}
          >
            Perbarui ekspedisi
          </Button>
          <Button
            disabled={
              form.formState.isSubmitting || loading || !expeditions.length
            }
          >
            {form.formState.isSubmitting
              ? "Mendaftarkan…"
              : "Daftar dan buat QR tetap"}
          </Button>
        </form>
      </CardContent>
    </Card>
  );
}
