"use client";
import { useEffect, useState } from "react";
import { apiAll, statuses } from "@/lib/api";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { FormError } from "@/features/access/form-parts";
type Event = { id: number; actor: string; action: string; created_at: string };
type Revision = {
  id: number;
  load_id: number;
  old_qty: number;
  new_qty: number;
  user_id: number;
  reason: string;
  created_at: string;
};
const labels = {
  ...statuses,
  cancelled: "Batal muat oleh satpam",
  gate_in: "Kendaraan masuk",
  cancellation_requested: "Pembatalan diajukan",
  cancellation_empty_confirmed:
    "Kendaraan kosong dan pengembalian dikonfirmasi",
  cancellation_approved: "Persetujuan pembatalan (riwayat lama)",
  cancellation_empty_weighed: "Timbang kosong pembatalan",
  load_added: "Muatan ditambahkan",
  load_revised: "Qty muatan direvisi",
  weigh_empty: "Timbang kosong",
  weigh_loaded: "Timbang isi",
  vehicle_type_set: "Tipe mobil dipilih",
};
const date = (value: string) =>
  new Date(value).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" });
export default function VisitHistory({ id }: { id: string }) {
  const [data, setData] = useState<{
    events: Event[];
    revisions: Revision[];
  } | null>(null);
  const [error, setError] = useState("");
  const [retry, setRetry] = useState(0);
  useEffect(() => {
    let live = true;
    Promise.all([
      apiAll<Event>(`/visits/${id}/audit`),
      apiAll<Revision>(`/visits/${id}/revisions`),
    ])
      .then(([events, revisions]) => {
        if (live) {
          setData({ events, revisions });
          setError("");
        }
      })
      .catch((e) => {
        if (live) setError(e.message);
      });
    return () => {
      live = false;
    };
  }, [id, retry]);
  if (error)
    return (
      <div>
        <FormError message={error} />
        <Button variant="outline" onClick={() => setRetry((v) => v + 1)}>
          Coba lagi
        </Button>
      </div>
    );
  if (!data) return <p role="status">Memuat riwayat…</p>;
  return (
    <div className="space-y-5">
      <section>
        <h3 className="mb-3 font-semibold">Riwayat proses (WIB)</h3>
        <ol className="space-y-3">
          {data.events.map((event) => (
            <li key={event.id} className="border-l-2 pl-3">
              <p>
                {labels[event.action as keyof typeof labels] ?? event.action}
              </p>
              <p className="text-sm text-muted-foreground">
                {date(event.created_at)} · {event.actor}
              </p>
            </li>
          ))}
        </ol>
        {!data.events.length && <p>Belum ada riwayat.</p>}
      </section>
      <section>
        <h3 className="mb-3 font-semibold">Revisi qty</h3>
        {data.revisions.length ? (
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Muatan ID</TableHead>
                  <TableHead>Qty lama</TableHead>
                  <TableHead>Qty baru</TableHead>
                  <TableHead>Petugas ID</TableHead>
                  <TableHead>Alasan</TableHead>
                  <TableHead>Waktu (WIB)</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {data.revisions.map((row) => (
                  <TableRow key={row.id}>
                    <TableCell>{row.load_id}</TableCell>
                    <TableCell>{row.old_qty}</TableCell>
                    <TableCell>{row.new_qty}</TableCell>
                    <TableCell>{row.user_id}</TableCell>
                    <TableCell>{row.reason}</TableCell>
                    <TableCell>{date(row.created_at)}</TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        ) : (
          <p className="text-sm text-muted-foreground">Belum ada revisi qty.</p>
        )}
      </section>
    </div>
  );
}
