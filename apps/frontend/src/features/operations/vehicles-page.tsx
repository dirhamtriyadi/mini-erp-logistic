"use client";
import { formatPlate } from "@/lib/plate";
import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { QRCodeSVG } from "qrcode.react";
import { Eye, Truck } from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import {
  api,
  apiAll,
  apiPage,
  statuses,
  vehicleQR,
  type VehicleIdentity,
  type VehicleLookup,
  type Visit,
  type PageResult,
} from "@/lib/api";
import { can, type Principal } from "@/lib/access";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import ManagementMenu from "./management-menu";
import { FormError } from "@/features/access/form-parts";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
} from "@/components/ui/alert-dialog";
import QRLookup from "./qr-lookup";
import type { Expedition } from "./catalog";

export default function VehiclesPage({
  user,
  qr,
}: {
  user: Principal;
  qr?: string;
}) {
  if (qr) return <VehicleDetail user={user} qr={qr} />;
  return <VehicleList user={user} />;
}
function VehicleList({ user }: { user: Principal }) {
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [sort, setSort] = useState("created_at");
  const [order, setOrder] = useState("desc");
  const [size, setSize] = useState(25);
  const [data, setData] = useState<PageResult<VehicleIdentity> | null>(null);
  const [error, setError] = useState("");
  const [version, setVersion] = useState(0);
  useEffect(() => {
    let live = true;
    const timer = setTimeout(() => {
      setData(null);
      apiPage<VehicleIdentity>(
        `/vehicles?q=${encodeURIComponent(q)}&page=${page}&per_page=${size}&sort_by=${sort}&order=${order}`,
      )
        .then((r) => {
          if (live) {
            setData(r);
            setError("");
          }
        })
        .catch((e) => {
          if (live) setError(e.message);
        });
    }, 250);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [q, page, sort, order, size, version]);
  return (
    <div className="space-y-5">
      <QRLookup />
      <Card>
        <CardHeader>
          <CardTitle>Kendaraan terdaftar</CardTitle>
          <p className="text-sm text-muted-foreground">
            Satu QR tetap per nomor polisi. Pindai atau cari kendaraan untuk
            masuk, memproses kunjungan, dan keluar.
          </p>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex flex-wrap gap-3">
            {(can(user, "vehicles.manage") || can(user, "visits.create")) && (
              <Button asChild>
                <Link href="/admin/registration">Daftar kendaraan</Link>
              </Button>
            )}
            <Button variant="outline" onClick={() => setVersion((v) => v + 1)}>
              Perbarui
            </Button>
            <Input
              className="max-w-sm"
              aria-label="Cari kendaraan"
              placeholder="Cari nopol atau nama supir…"
              value={q}
              onChange={(e) => {
                setQ(e.target.value);
                setPage(1);
              }}
            />
            <select
              aria-label="Urutkan kendaraan"
              value={sort}
              onChange={(e) => {
                setSort(e.target.value);
                setPage(1);
              }}
            >
              <option value="created_at">Tanggal daftar</option>
              <option value="plate">Nomor polisi</option>
            </select>
            <select
              aria-label="Arah urutan"
              value={order}
              onChange={(e) => {
                setOrder(e.target.value);
                setPage(1);
              }}
            >
              <option value="desc">Turun</option>
              <option value="asc">Naik</option>
            </select>
            <select
              aria-label="Per halaman"
              value={size}
              onChange={(e) => {
                setSize(Number(e.target.value));
                setPage(1);
              }}
            >
              {[10, 25, 50, 100].map((n) => (
                <option key={n} value={n}>
                  {n}
                </option>
              ))}
            </select>
          </div>
          <FormError message={error} />
          <div className="overflow-x-auto">
            <table className="w-full text-left text-sm">
              <thead>
                <tr>
                  {["No.", "Nopol", "Supir", "Ekspedisi", "Aksi"].map((h) => (
                    <th className="p-3" key={h}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {data?.data.map((v, i) => (
                  <tr className="border-t" key={v.id}>
                    <td className="p-3">{(page - 1) * size + i + 1}</td>
                    <td className="p-3 font-medium">{formatPlate(v.plate)}</td>
                    <td className="p-3">{v.driver_name}</td>
                    <td className="p-3">{v.expedition?.name || "—"}</td>
                    <td className="p-3">
                      <ManagementMenu
                        user={user}
                        resource="vehicles"
                        id={v.qr_code}
                        onDeleted={() => setVersion((x) => x + 1)}
                        label={formatPlate(v.plate)}
                        actions={[
                          {
                            label: "Buka kendaraan & QR",
                            icon: Eye,
                            href: `/admin/vehicles/${v.qr_code}`,
                          },
                        ]}
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          {!data && !error && <p>Memuat kendaraan…</p>}
          {data && !data.data.length && (
            <p>
              Belum ada kendaraan yang sesuai. Kendaraan yang sudah terdaftar
              dapat dicari oleh petugas; supir hanya melihat kendaraan dari sesi
              pendaftarannya.
            </p>
          )}
          <div className="flex items-center gap-3">
            <Button
              variant="outline"
              disabled={!data?.meta.has_previous}
              onClick={() => setPage((p) => p - 1)}
            >
              Sebelumnya
            </Button>
            <span>
              Halaman {page} · {data?.meta.total ?? 0} kendaraan
            </span>
            <Button
              variant="outline"
              disabled={!data?.meta.has_next}
              onClick={() => setPage((p) => p + 1)}
            >
              Berikutnya
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
function VehicleDetail({ user, qr }: { user: Principal; qr: string }) {
  const router = useRouter();
  const [data, setData] = useState<VehicleLookup | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const svg = useRef<HTMLDivElement>(null);
  const refresh = useCallback(async () => {
    setBusy(true);
    try {
      setData(await api<VehicleLookup>(`/vehicles/${qr}`));
      setError("");
    } catch (e) {
      setError((e as Error).message);
      setData(null);
    } finally {
      setBusy(false);
    }
  }, [qr]);
  useEffect(() => {
    let live = true;
    api<VehicleLookup>(`/vehicles/${qr}`)
      .then((r) => {
        if (live) setData(r);
      })
      .catch((e) => {
        if (live) setError(e.message);
      });
    return () => {
      live = false;
    };
  }, [qr]);
  return (
    <div className="space-y-5">
      <div className="flex gap-3">
        <Button asChild variant="outline">
          <Link href="/admin/vehicles">Daftar kendaraan</Link>
        </Button>
        <Button
          variant="outline"
          disabled={busy}
          onClick={() => void refresh()}
        >
          Perbarui status
        </Button>
      </div>
      <FormError message={error} />
      {data && (
        <>
          <ManagementMenu
            user={user}
            resource="vehicles"
            id={qr}
            label={formatPlate(data.vehicle.plate)}
            onDeleted={() => router.push("/admin/vehicles")}
          />
          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-3">
                <Truck />
                {formatPlate(data.vehicle.plate)}
              </CardTitle>
              <p>
                {data.vehicle.driver_name} ·{" "}
                {data.vehicle.expedition?.name || "Ekspedisi belum diisi"}
              </p>
              <a
                className="text-primary underline"
                href={`tel:${data.vehicle.phone}`}
              >
                {data.vehicle.phone}
              </a>
            </CardHeader>
            <CardContent className="flex flex-wrap items-center gap-6">
              <div ref={svg} className="rounded-xl bg-white p-4">
                <QRCodeSVG
                  value={vehicleQR(data.vehicle, "")}
                  size={220}
                  marginSize={4}
                />
              </div>
              <div className="max-w-sm space-y-4">
                <h2 className="font-semibold">QR kendaraan tetap</h2>
                <p className="text-sm text-muted-foreground">
                  Simpan QR ini untuk kunjungan berikutnya. Satpam mengonfirmasi
                  identitas supir saat masuk. QR bukan izin keluar.
                </p>
                <Button
                  variant="outline"
                  onClick={() => {
                    const element = svg.current?.querySelector("svg");
                    if (!element) return;
                    const url = URL.createObjectURL(
                      new Blob(
                        [new XMLSerializer().serializeToString(element)],
                        { type: "image/svg+xml" },
                      ),
                    );
                    const a = document.createElement("a");
                    a.href = url;
                    a.download = `QR-${formatPlate(data.vehicle.plate)}.svg`;
                    a.click();
                    setTimeout(() => URL.revokeObjectURL(url), 1000);
                  }}
                >
                  Unduh QR
                </Button>
              </div>
            </CardContent>
          </Card>
          {data.active_visit ? (
            <Card>
              <CardHeader>
                <CardTitle>
                  Kunjungan aktif · {data.active_visit.queue_number}
                </CardTitle>
                <p>{statuses[data.active_visit.status]}</p>
              </CardHeader>
              <CardContent>
                <Button asChild>
                  <Link href={`/admin/operations/${data.active_visit.id}`}>
                    Buka proses / konfirmasi keluar
                  </Link>
                </Button>
                <p className="mt-3 text-sm text-muted-foreground">
                  Scan ulang membuka kunjungan ini. Transaksi baru dapat dibuat
                  setelah kendaraan keluar.
                </p>
              </CardContent>
            </Card>
          ) : can(user, "gate_in.create") ? (
            <EntryForm key={data.last_visit_id} data={data} />
          ) : (
            <p className="rounded-xl border p-5">
              Tidak ada kunjungan aktif. Tunjukkan QR kepada satpam untuk
              konfirmasi masuk.
            </p>
          )}
        </>
      )}
    </div>
  );
}
const entrySchema = z.object({
  driver_name: z.string().trim().min(2).max(100),
  phone: z.string().trim().min(8).max(32),
  expedition_id: z.string().regex(/^[1-9]\d*$/, "Pilih ekspedisi"),
});
function EntryForm({ data }: { data: VehicleLookup }) {
  const router = useRouter();
  const [expeditions, setExpeditions] = useState<Expedition[]>([]);
  const [error, setError] = useState("");
  const [pending, setPending] = useState<z.infer<typeof entrySchema> | null>(
    null,
  );
  const [busy, setBusy] = useState(false);
  const form = useForm<z.infer<typeof entrySchema>>({
    resolver: zodResolver(entrySchema),
    defaultValues: {
      driver_name: data.vehicle.driver_name,
      phone: data.vehicle.phone,
      expedition_id: data.vehicle.expedition_id
        ? String(data.vehicle.expedition_id)
        : "",
    },
  });
  const expeditionID = useWatch({
    control: form.control,
    name: "expedition_id",
  });
  useEffect(() => {
    let live = true;
    apiAll<Expedition>("/expeditions")
      .then((r) => {
        if (live) setExpeditions(r);
      })
      .catch((e) => {
        if (live) setError(e.message);
      });
    return () => {
      live = false;
    };
  }, []);
  return (
    <Card>
      <CardHeader>
        <CardTitle>Konfirmasi kendaraan masuk</CardTitle>
        <p className="text-sm text-muted-foreground">
          Pastikan kendaraan hadir di gerbang. Perbarui identitas jika supir
          atau ekspedisi berubah; riwayat sebelumnya tetap tersimpan.
        </p>
      </CardHeader>
      <CardContent>
        <FormError message={error} />
        <form
          className="grid max-w-2xl gap-4"
          onSubmit={form.handleSubmit(setPending)}
        >
          {(["driver_name", "phone"] as const).map((key) => (
            <label key={key}>
              {key === "phone" ? "Nomor kontak supir" : "Nama supir"}
              <Input {...form.register(key)} />
              <span className="text-destructive">
                {form.formState.errors[key]?.message}
              </span>
            </label>
          ))}
          <label>
            Ekspedisi
            <select
              aria-label="Ekspedisi"
              {...form.register("expedition_id")}
              value={expeditionID}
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
          <Button disabled={busy || !expeditions.length}>
            Konfirmasi masuk & buat antrian
          </Button>
        </form>
        <AlertDialog
          open={!!pending}
          onOpenChange={(open) => {
            if (!open && !busy) setPending(null);
          }}
        >
          <AlertDialogContent>
            <AlertDialogHeader>
              <AlertDialogTitle>Catat kendaraan masuk?</AlertDialogTitle>
              <AlertDialogDescription>
                {formatPlate(data.vehicle.plate)} · {pending?.driver_name}.
                Waktu masuk, nama satpam, dan antrian baru akan dicatat.
              </AlertDialogDescription>
            </AlertDialogHeader>
            <AlertDialogFooter>
              <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
              <Button
                disabled={busy}
                onClick={async () => {
                  if (!pending) return;
                  setBusy(true);
                  setError("");
                  try {
                    const v = await api<Visit>(
                      `/vehicles/${data.vehicle.qr_code}/entry`,
                      {
                        ...pending,
                        expedition_id: Number(pending.expedition_id),
                        previous_visit_id: data.last_visit_id,
                      },
                    );
                    router.push(`/admin/operations/${v.id}`);
                  } catch (e) {
                    setError((e as Error).message);
                    setPending(null);
                  } finally {
                    setBusy(false);
                  }
                }}
              >
                Ya, kendaraan masuk
              </Button>
            </AlertDialogFooter>
          </AlertDialogContent>
        </AlertDialog>
      </CardContent>
    </Card>
  );
}
