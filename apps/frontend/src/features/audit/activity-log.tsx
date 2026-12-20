"use client";
import { Eye } from "lucide-react";
import { RowActions } from "@/components/shared/row-actions";
import { DetailDialog } from "@/components/shared/detail-dialog";
import { useEffect, useState } from "react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { zodResolver } from "@hookform/resolvers/zod";
import { api, apiPage, type PageResult } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
const schema = z.object({
  q: z.string().max(100),
  kind: z.string(),
  scope: z.enum(["important", "all"]),
  resource: z.string().max(128),
  actor_id: z.string().regex(/^\d*$/, "ID harus angka"),
  request_id: z.string().max(128),
  status: z.string().regex(/^(|[1-5]\d{2})$/, "Status HTTP 100–599"),
  from: z.string(),
  to: z.string(),
  order: z.enum(["asc", "desc"]),
});
type Filters = z.infer<typeof schema>;
const defaults: Filters = {
  q: "",
  kind: "",
  scope: "important",
  resource: "",
  actor_id: "",
  request_id: "",
  status: "",
  from: "",
  to: "",
  order: "desc",
};
type Activity = {
  id: number;
  kind: string;
  request_id: string;
  actor_id: number | null;
  actor_name: string;
  attempted_subject: string;
  db_user: string;
  action: string;
  resource: string;
  resource_id: string;
  method: string;
  route: string;
  status: number | null;
  ip_address: string;
  user_agent: string;
  duration_ms: number | null;
  before_data: unknown;
  after_data: unknown;
  credential_changed: boolean;
  created_at: string;
};
const labels: Record<string, string> = {
  request_started: "Request masuk",
  request_completed: "Hasil request",
  data_change: "Perubahan data",
};
export default function ActivityLog() {
  const form = useForm<Filters>({
    resolver: zodResolver(schema),
    defaultValues: defaults,
  });
  const [filters, setFilters] = useState(defaults);
  const [page, setPage] = useState(1);
  const [reload, setReload] = useState(0);
  const [result, setResult] = useState<PageResult<Activity> | null>(null);
  const [selected, setSelected] = useState<Activity | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(true);
  useEffect(() => {
    let active = true;
    const query = new URLSearchParams({
      page: String(page),
      per_page: "25",
      sort_by: "created_at",
    });
    Object.entries(filters).forEach(([key, value]) => {
      if (value) query.set(key, value);
    });
    apiPage<Activity>(`/admin/activity-logs?${query}`)
      .then((data) => {
        if (active) setResult(data);
      })
      .catch((e) => {
        if (active) {
          setResult(null);
          setError((e as Error).message);
        }
      })
      .finally(() => {
        if (active) setBusy(false);
      });
    return () => {
      active = false;
    };
  }, [filters, page, reload]);
  return (
    <Card>
      <CardHeader>
        <CardTitle>Audit aktivitas sistem</CardTitle>
        <p className="text-sm text-muted-foreground">
          Telusuri perubahan data, login, ekspor, dan permintaan gagal.
          Pembacaan rutin tidak menambah audit. Pilih seluruh riwayat untuk
          melihat log lama, lalu gunakan request ID untuk menghubungkan kejadian
          yang sama.
        </p>
      </CardHeader>
      <CardContent className="space-y-4">
        <form
          onSubmit={form.handleSubmit((values) => {
            setBusy(true);
            setError("");
            setPage(1);
            setFilters(values);
            setSelected(null);
          })}
          className="grid gap-3 md:grid-cols-3"
        >
          <label>
            Cari aktivitas
            <Input
              {...form.register("q")}
              placeholder="Nama pelaku atau aksi"
            />
          </label>
          <label>
            Cakupan
            <select
              className="w-full rounded border p-2"
              {...form.register("scope")}
            >
              <option value="important">Aktivitas penting</option>
              <option value="all">Seluruh riwayat tersimpan</option>
            </select>
          </label>
          <label>
            Jenis
            <select
              className="w-full rounded border p-2"
              {...form.register("kind")}
            >
              <option value="">Semua</option>
              {Object.entries(labels).map(([key, label]) => (
                <option key={key} value={key}>
                  {label}
                </option>
              ))}
            </select>
          </label>
          <label>
            Data terkait
            <Input
              {...form.register("resource")}
              placeholder="users, visits, loads, …"
            />
          </label>
          <label>
            ID pengguna
            <Input {...form.register("actor_id")} inputMode="numeric" />
          </label>
          <label>
            Request ID
            <Input {...form.register("request_id")} />
          </label>
          <label>
            Status HTTP
            <Input
              {...form.register("status")}
              placeholder="200, 403, 500, …"
            />
          </label>
          <label>
            Dari (WIB)
            <Input type="date" {...form.register("from")} />
          </label>
          <label>
            Sampai (WIB)
            <Input type="date" {...form.register("to")} />
          </label>
          <label>
            Urutan
            <select
              className="w-full rounded border p-2"
              {...form.register("order")}
            >
              <option value="desc">Terbaru</option>
              <option value="asc">Terlama</option>
            </select>
          </label>
          <div className="flex gap-2">
            <Button disabled={busy}>Terapkan</Button>
            <Button
              type="button"
              variant="outline"
              disabled={busy}
              onClick={() => {
                setBusy(true);
                setError("");
                setReload((n) => n + 1);
              }}
            >
              Muat ulang
            </Button>
          </div>
          {Object.values(form.formState.errors).map((e, i) => (
            <p key={i} role="alert" className="text-sm text-destructive">
              {e.message}
            </p>
          ))}
        </form>
        {error && (
          <p role="alert" className="text-destructive">
            {error}
          </p>
        )}
        {busy ? (
          <p>Memuat aktivitas…</p>
        ) : (
          <div className="overflow-x-auto">
            <table
              aria-label="Audit aktivitas"
              className="w-full text-left text-sm"
            >
              <thead>
                <tr className="border-b">
                  <th>No.</th>
                  <th className="p-2">Waktu (WIB)</th>
                  <th>Pelaku</th>
                  <th>Jenis / aksi</th>
                  <th>Data / hasil</th>
                  <th>Aksi</th>
                </tr>
              </thead>
              <tbody>
                {result?.data.map((row, index) => (
                  <tr key={row.id} className="border-b">
                    <td>
                      {((result?.meta.page ?? page) - 1) *
                        (result?.meta.per_page ?? 25) +
                        index +
                        1}
                    </td>
                    <td className="p-2 whitespace-nowrap">
                      {new Date(row.created_at).toLocaleString("id-ID", {
                        timeZone: "Asia/Jakarta",
                      })}
                    </td>
                    <td>
                      {row.actor_name}
                      <span className="block text-xs text-muted-foreground">
                        {row.actor_id ? `User #${row.actor_id}` : row.db_user}
                      </span>
                    </td>
                    <td>
                      {labels[row.kind]}
                      <span className="block text-xs">{row.action}</span>
                    </td>
                    <td>
                      {row.resource
                        ? `${row.resource} #${row.resource_id}`
                        : (row.status ?? "Belum ada hasil")}
                    </td>
                    <td>
                      <RowActions
                        label={`aktivitas #${row.id}`}
                        actions={[
                          {
                            label: "Detail",
                            icon: Eye,
                            onSelect: async () => {
                              try {
                                setError("");
                                setSelected(
                                  await api<Activity>(
                                    `/admin/activity-logs/${row.id}`,
                                  ),
                                );
                              } catch (e) {
                                setSelected(null);
                                setError((e as Error).message);
                              }
                            },
                          },
                        ]}
                      />
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
            {result?.data.length === 0 && (
              <p className="p-4">Tidak ada aktivitas sesuai filter.</p>
            )}
          </div>
        )}
        <div className="flex items-center gap-3">
          <Button
            variant="outline"
            disabled={busy || !result?.meta.has_previous}
            onClick={() => {
              setBusy(true);
              setError("");
              setPage((n) => n - 1);
            }}
          >
            Sebelumnya
          </Button>
          <span>
            Halaman {page} · {result?.meta.total ?? 0} catatan
          </span>
          <Button
            variant="outline"
            disabled={busy || !result?.meta.has_next}
            onClick={() => {
              setBusy(true);
              setError("");
              setPage((n) => n + 1);
            }}
          >
            Berikutnya
          </Button>
        </div>
        {selected && (
          <DetailDialog
            open
            onClose={() => setSelected(null)}
            title={`Aktivitas #${selected.id}`}
            description="Pelaku, informasi request, dan perubahan data."
          >
            <p className="break-all text-sm">
              Request ID: {selected.request_id || "Operasi database langsung"}
            </p>
            <p className="text-sm">
              IP: {selected.ip_address || "—"} · Durasi:{" "}
              {selected.duration_ms ?? "—"} ms · {selected.user_agent}
            </p>
            {selected.attempted_subject && (
              <p className="text-sm">
                Identitas yang dicoba: {selected.attempted_subject} (input
                pengguna; bukan bukti autentikasi)
              </p>
            )}
            {selected.credential_changed && (
              <p>Kredensial berubah; nilainya tidak disimpan di audit.</p>
            )}
            <div className="grid gap-3 md:grid-cols-2">
              {(["before_data", "after_data"] as const).map((key) => (
                <div key={key}>
                  <h4 className="font-medium">
                    {key === "before_data" ? "Sebelum" : "Sesudah"}
                  </h4>
                  <pre className="max-h-96 overflow-auto rounded bg-muted p-3 text-xs">
                    {JSON.stringify(selected[key], null, 2)}
                  </pre>
                </div>
              ))}
            </div>
            {selected.request_id && (
              <Button
                variant="outline"
                onClick={() => {
                  const next = { ...defaults, request_id: selected.request_id };
                  form.reset(next);
                  setFilters(next);
                  setBusy(true);
                  setError("");
                  setPage(1);
                  setSelected(null);
                }}
              >
                Telusuri request ini
              </Button>
            )}
          </DetailDialog>
        )}
      </CardContent>
    </Card>
  );
}
