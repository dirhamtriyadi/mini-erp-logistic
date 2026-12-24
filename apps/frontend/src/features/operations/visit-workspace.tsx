"use client";
import { formatPlate } from "@/lib/plate";
import { useCallback, useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter } from "next/navigation";
import ManagementMenu from "./management-menu";
import { useVisiblePolling } from "@/hooks/use-visible-polling";
import { QRCodeSVG } from "qrcode.react";
import {
  api,
  statuses,
  canExit,
  vehicleQR,
  weightText,
  type VehicleType,
  type Visit,
} from "@/lib/api";
import { can, type Principal } from "@/lib/access";
import { itemsFor, vehicleTypesFor, type Item } from "./catalog";
import VehicleTypeForm from "./vehicle-type-form";
import WeightComparisonPanel from "./weight-comparison";
import CancellationPanel from "./cancellation-panel";
import OperationForm from "./operation-form";
import VisitHistory from "@/features/dashboard/visit-history";
import { FormError } from "@/features/access/form-parts";
import { Button } from "@/components/ui/button";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
} from "@/components/ui/alert-dialog";
const steps = [
  "registered",
  "queued",
  "loading",
  "loaded",
  "weighed",
  "waiting_exit",
  "exited",
];
export default function VisitWorkspace({
  id,
  user,
}: {
  id: string;
  user: Principal;
}) {
  const router = useRouter();
  const [visit, setVisit] = useState<Visit | null>(null);
  const [items, setItems] = useState<Item[]>([]);
  const [catalogError, setCatalogError] = useState("");
  const [vehicleTypes, setVehicleTypes] = useState<VehicleType[]>([]);
  const [vehicleTypeError, setVehicleTypeError] = useState("");
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [busy, setBusy] = useState(false);
  const [fresh, setFresh] = useState(false);
  const [confirmation, setConfirmation] = useState<"complete" | "exit" | null>(
    null,
  );
  const [history, setHistory] = useState(0);
  const lock = useRef(false);
  const sequence = useRef(0);
  const svgBox = useRef<HTMLDivElement>(null);
  const readable = can(user, "visits.read") || can(user, "visits.read.own");
  const refresh = useCallback(async () => {
    if (lock.current) return;
    lock.current = true;
    const generation = ++sequence.current;
    setBusy(true);
    try {
      const row = await api<Visit>(`/visits/${id}`);
      if (generation === sequence.current) {
        setVisit(row);
        setFresh(true);
        setError("");
      }
    } catch (e) {
      if (generation === sequence.current) {
        setError((e as Error).message);
        setFresh(false);
      }
    } finally {
      lock.current = false;
      if (generation === sequence.current) setBusy(false);
    }
  }, [id]);
  const poll = useCallback(async () => {
    if (!document.activeElement?.closest("form") && !confirmation)
      await refresh();
  }, [confirmation, refresh]);
  useVisiblePolling(poll, readable, 10000);
  const canAddLoads = can(user, "loads.add");
  // Catalog reads happen only for warehouse entry, never for every item selection.
  useEffect(() => {
    if (!canAddLoads) return;
    let live = true;
    itemsFor(user.user_id)
      .then((data) => {
        if (live) setItems(data);
      })
      .catch((e) => {
        if (live) setCatalogError(e.message);
      });
    vehicleTypesFor(user.user_id)
      .then((data) => {
        if (live) setVehicleTypes(data);
      })
      .catch((e) => {
        if (live) setVehicleTypeError(e.message);
      });
    return () => {
      live = false;
    };
  }, [user.user_id, canAddLoads]);
  async function act(
    action: string,
    body: Record<string, unknown> = {},
    method = "POST",
  ) {
    if (lock.current || !fresh) return false;
    lock.current = true;
    setBusy(true);
    setFresh(false);
    setError("");
    setNotice("");
    let saved = false;
    try {
      await api(`/visits/${id}/${action}`, body, method);
      saved = true;
      setNotice("Perubahan berhasil disimpan.");
      setHistory((v) => v + 1);
    } catch (e) {
      setError(
        `${(e as Error).message}. Periksa status terbaru sebelum mengulangi.`,
      );
    }
    try {
      setVisit(await api<Visit>(`/visits/${id}`));
      setFresh(true);
    } catch {
      setError(
        saved
          ? "Perubahan tersimpan, tetapi detail belum dapat dimuat. Klik Perbarui status."
          : "Status belum dapat dipastikan. Klik Perbarui status sebelum mengulangi aksi.",
      );
    } finally {
      lock.current = false;
      setBusy(false);
    }
    return saved;
  }
  if (!readable) return <p>Anda tidak memiliki akses membaca kunjungan.</p>;
  const allowed =
    visit &&
    (can(user, "visits.read") ||
      (user.driver_session_id
        ? user.driver_session_id === visit.driver_session_id
        : !!user.phone && user.phone === visit.phone));
  const ready = !!visit && canExit(visit);
  const disabled = busy || !fresh;
  const vehicleTypeName =
    visit?.vehicle_type_name_at_load || visit?.vehicle_type?.name;
  return (
    <div className="space-y-5">
      <div className="flex flex-wrap gap-2">
        <Button asChild variant="outline">
          <Link href="/admin/operations">Kembali ke antrian</Link>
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
      {visit && (
        <ManagementMenu
          user={user}
          resource="visits"
          id={id}
          label={visit.queue_number}
          onDeleted={() => router.push("/admin/operations")}
        />
      )}
      {notice && (
        <p role="status" className="rounded border p-3">
          {notice}
        </p>
      )}
      {!visit && (
        <p role="status">
          {busy ? "Memuat kendaraan…" : "Data kendaraan belum tersedia."}
        </p>
      )}
      {allowed && (
        <>
          <Card>
            <CardHeader>
              <CardTitle>
                {visit.queue_number} · {formatPlate(visit.vehicle.plate)}
              </CardTitle>
              <p>
                {visit.driver_name} · {visit.expedition.name}
              </p>
              <p className="text-sm">
                Kontak supir:{" "}
                <a
                  className="text-primary underline"
                  href={`tel:${visit.phone}`}
                >
                  {visit.phone}
                </a>
              </p>
              <Badge variant="secondary">{statuses[visit.status]}</Badge>
            </CardHeader>
            <CardContent className="space-y-4">
              {!visit.cancellation && (
                <ol className="grid gap-2 sm:grid-cols-2 lg:grid-cols-4">
                  {steps.map((step, index) => (
                    <li
                      key={step}
                      className={`rounded border p-3 text-sm ${index <= steps.indexOf(visit.status) ? "border-primary bg-primary/5" : "text-muted-foreground"}`}
                    >
                      {index + 1}.{" "}
                      {step === "loaded" ? "Muat selesai" : statuses[step]}{" "}
                      {index <= steps.indexOf(visit.status) ? "✓" : ""}
                    </li>
                  ))}
                </ol>
              )}
              <div className="flex flex-wrap items-center gap-5">
                <div ref={svgBox} className="rounded bg-white p-3">
                  <QRCodeSVG
                    value={vehicleQR(visit.vehicle, visit.id)}
                    size={220}
                    marginSize={4}
                    title={`QR tetap ${formatPlate(visit.vehicle.plate)}`}
                  />
                </div>
                <div className="space-y-3">
                  <p className="max-w-sm text-sm text-muted-foreground">
                    QR ini digunakan pada proses gudang, timbang, dan gate out.
                    Pemindai tetap harus login dan memiliki akses.
                  </p>
                  <Button
                    variant="outline"
                    onClick={() => {
                      const svg = svgBox.current?.querySelector("svg");
                      if (!svg) return;
                      const url = URL.createObjectURL(
                        new Blob([new XMLSerializer().serializeToString(svg)], {
                          type: "image/svg+xml",
                        }),
                      );
                      const link = document.createElement("a");
                      link.href = url;
                      link.download = `QR-${formatPlate(visit.vehicle.plate)}.svg`;
                      link.click();
                      setTimeout(() => URL.revokeObjectURL(url), 1000);
                    }}
                  >
                    Unduh QR
                  </Button>
                </div>
              </div>
            </CardContent>
          </Card>
          <Card>
            <CardHeader>
              <CardTitle>Data muatan</CardTitle>
            </CardHeader>
            <CardContent>
              <p className="mb-3 text-sm">
                Tipe mobil:{" "}
                <strong>{vehicleTypeName || "Belum dipilih"}</strong>
              </p>
              <div className="overflow-x-auto">
                <table className="w-full text-left text-sm">
                  <thead>
                    <tr>
                      <th className="p-2">No.</th>
                      <th className="p-2">Barang</th>
                      <th className="p-2">Qty</th>
                      <th className="p-2">Satuan</th>
                      <th className="p-2">Berat / satuan (kg)</th>
                    </tr>
                  </thead>
                  <tbody>
                    {visit.loads?.map((load, index) => (
                      <tr key={load.id} className="border-t">
                        <td className="p-2">{index + 1}</td>
                        <td className="p-2">{load.item.name}</td>
                        <td className="p-2">{load.qty}</td>
                        <td className="p-2">{load.unit}</td>
                        <td className="p-2">
                          {load.unit_weight_kg ?? "Belum ada acuan"}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              {!visit.loads?.length && (
                <p className="py-4 text-muted-foreground">Belum ada muatan.</p>
              )}
            </CardContent>
          </Card>
          <WeightComparisonPanel comparison={visit.weight_comparison} />
          <CancellationPanel
            visit={visit}
            user={user}
            disabled={disabled}
            submit={act}
          />
          {visit.gate_entry && (
            <p className="text-sm text-muted-foreground">
              Masuk:{" "}
              {new Date(visit.gate_entry.created_at).toLocaleString("id-ID")} ·
              Satpam: {visit.gate_entry.user_name}
            </p>
          )}
          {visit.status === "queued" && can(user, "loads.start") && (
            <Button disabled={disabled} onClick={() => void act("start")}>
              Mulai muat
            </Button>
          )}
          {["queued", "loading"].includes(visit.status) &&
            visit.weighing?.empty_weight == null &&
            can(user, "weighings.create") && (
              <OperationForm
                kind="weigh-empty"
                visit={visit}
                items={items}
                disabled={disabled}
                submit={act}
              />
            )}
          {visit.status === "loading" && (
            <div className="grid gap-5 lg:grid-cols-2">
              {can(user, "loads.add") && (
                <div className="space-y-3">
                  <FormError message={catalogError} />
                  <Button
                    variant="outline"
                    disabled={busy}
                    onClick={async () => {
                      try {
                        setItems(await itemsFor(user.user_id, true));
                        setCatalogError("");
                      } catch (e) {
                        setCatalogError((e as Error).message);
                      }
                    }}
                  >
                    Perbarui master barang
                  </Button>
                  <OperationForm
                    kind="load"
                    visit={visit}
                    items={items.filter(
                      (i) => !visit.loads?.some((l) => l.item.id === i.id),
                    )}
                    disabled={disabled}
                    submit={act}
                  />
                </div>
              )}
              {can(user, "loads.add") && (
                <div className="space-y-3">
                  <FormError message={vehicleTypeError} />
                  <Button
                    variant="outline"
                    disabled={busy}
                    onClick={async () => {
                      try {
                        setVehicleTypes(
                          await vehicleTypesFor(user.user_id, true),
                        );
                        setVehicleTypeError("");
                      } catch (e) {
                        setVehicleTypeError((e as Error).message);
                      }
                    }}
                  >
                    Perbarui master tipe mobil
                  </Button>
                  <VehicleTypeForm
                    key={visit.vehicle_type_id ?? "none"}
                    visit={visit}
                    types={vehicleTypes}
                    disabled={disabled}
                    submit={act}
                  />
                </div>
              )}
              {can(user, "loads.revise") && !!visit.loads?.length && (
                <OperationForm
                  kind="revise"
                  visit={visit}
                  items={items}
                  disabled={disabled}
                  submit={act}
                />
              )}
              {can(user, "loads.complete") && (
                <div className="space-y-2">
                  <Button
                    disabled={
                      disabled || !visit.loads?.length || !visit.vehicle_type_id
                    }
                    onClick={() => setConfirmation("complete")}
                  >
                    Muat selesai
                  </Button>
                  {(!visit.loads?.length || !visit.vehicle_type_id) && (
                    <p className="text-sm text-muted-foreground">
                      {!visit.loads?.length
                        ? "Muatan belum diisi oleh gudang."
                        : "Tipe mobil belum dipilih oleh gudang."}
                    </p>
                  )}
                </div>
              )}
            </div>
          )}
          {visit.status === "loaded" && can(user, "weighings.create") && (
            <OperationForm
              kind="weigh"
              visit={visit}
              items={items}
              disabled={disabled}
              submit={act}
            />
          )}
          {visit.weighing && (
            <Card>
              <CardHeader>
                <CardTitle>
                  {visit.cancellation
                    ? "Hasil timbang sebelum pembatalan (bukan pengiriman)"
                    : "Hasil timbang"}
                </CardTitle>
              </CardHeader>
              <CardContent>
                <dl className="grid gap-4 sm:grid-cols-3">
                  <div>
                    <dt>Kosong</dt>
                    <dd>{weightText(visit.weighing.empty_weight)}</dd>
                  </div>
                  <div>
                    <dt>Isi</dt>
                    <dd>{weightText(visit.weighing.loaded_weight)}</dd>
                  </div>
                  <div>
                    <dt>Netto</dt>
                    <dd>{weightText(visit.weighing.net_weight)}</dd>
                  </div>
                </dl>
              </CardContent>
            </Card>
          )}
          {can(user, "gate_out.create") && (
            <section
              className={`space-y-4 rounded-xl border p-6 ${ready && fresh ? "border-emerald-600 bg-emerald-50 text-emerald-950 dark:bg-emerald-950 dark:text-emerald-100" : "bg-muted"}`}
            >
              <h2 className="text-xl font-semibold">
                {visit.gate_out
                  ? "SUDAH KELUAR"
                  : ready && fresh
                    ? "IZIN KELUAR"
                    : "BELUM BOLEH KELUAR"}
              </h2>
              {visit.cancellation ? (
                <p>
                  Keluar tanpa muatan ·{" "}
                  {ready
                    ? "pembatalan tercatat, kendaraan boleh keluar"
                    : "selesaikan persyaratan pembatalan di atas"}
                </p>
              ) : (
                <ul className="space-y-1">
                  <li>Registrasi: tercatat</li>
                  <li>
                    Muatan:{" "}
                    {visit.loads?.length && steps.indexOf(visit.status) >= 3
                      ? "selesai"
                      : "belum selesai"}
                  </li>
                  <li>
                    Timbang isi:{" "}
                    {visit.weighing?.loaded_weight != null
                      ? "selesai"
                      : "belum selesai"}
                  </li>
                </ul>
              )}
              {!visit.gate_out && (
                <Button
                  disabled={disabled || !ready}
                  onClick={() => setConfirmation("exit")}
                >
                  Kendaraan keluar
                </Button>
              )}
            </section>
          )}
          {visit.gate_out && (
            <p className="rounded border p-4">
              Keluar{" "}
              {new Date(visit.gate_out.created_at).toLocaleString("id-ID", {
                timeZone: "Asia/Jakarta",
              })}{" "}
              WIB · Satpam: {visit.gate_out.user_name}
            </p>
          )}
          {can(user, "audit.read") && (
            <Card>
              <CardHeader>
                <CardTitle>Riwayat kunjungan</CardTitle>
              </CardHeader>
              <CardContent>
                <VisitHistory key={history} id={id} />
              </CardContent>
            </Card>
          )}
          <AlertDialog
            open={!!confirmation}
            onOpenChange={(open) => {
              if (!open && !busy) setConfirmation(null);
            }}
          >
            <AlertDialogContent>
              <AlertDialogHeader>
                <AlertDialogTitle>
                  {confirmation === "exit"
                    ? "Catat kendaraan keluar?"
                    : "Selesaikan proses muat?"}
                </AlertDialogTitle>
                <AlertDialogDescription>
                  {formatPlate(visit.vehicle.plate)} · {visit.driver_name}.{" "}
                  {confirmation === "exit"
                    ? "Waktu dan nama petugas akan dicatat. Kendaraan tidak dapat dikeluarkan dua kali."
                    : "Pastikan qty dan tipe mobil sudah benar. Muatan tidak dapat direvisi setelah selesai."}
                </AlertDialogDescription>
              </AlertDialogHeader>
              <AlertDialogFooter>
                <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
                <Button
                  disabled={disabled}
                  onClick={async () => {
                    if (confirmation && (await act(confirmation)))
                      setConfirmation(null);
                  }}
                >
                  Ya, konfirmasi
                </Button>
              </AlertDialogFooter>
            </AlertDialogContent>
          </AlertDialog>
        </>
      )}
    </div>
  );
}
