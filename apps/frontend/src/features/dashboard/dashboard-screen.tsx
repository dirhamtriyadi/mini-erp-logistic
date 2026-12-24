"use client";
import { formatPlate } from "@/lib/plate";
import { usePathname, useRouter } from "next/navigation";
import WeightComparisonPanel from "@/features/operations/weight-comparison";
import VisitHistory from "./visit-history";
import TrashPage from "@/features/trash/trash-page";
import OperationalCharts from "./operational-charts";
import type { OperationalMetrics } from "./operational-charts";
import WhatsAppConnection from "@/features/whatsapp/connection-page";
import VisitWorkspace from "@/features/operations/visit-workspace";
import VehiclesPage from "@/features/operations/vehicles-page";
import Registration from "@/features/operations/registration";
import QRLookup from "@/features/operations/qr-lookup";
import { clearCatalogCache } from "@/features/operations/catalog";
import { useVisiblePolling } from "@/hooks/use-visible-polling";
import { Eye, Play } from "lucide-react";
import ManagementMenu from "@/features/operations/management-menu";
import IdentityEdit from "@/features/operations/identity-edit";
import { DetailDialog } from "@/components/shared/detail-dialog";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  Truck,
  Warehouse,
  Scale,
  LoaderCircle,
  Download,
  Search,
  ArrowUpRight,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import {
  api,
  apiPage,
  ApiError,
  statuses,
  weightText,
  type Visit,
} from "@/lib/api";
import AdminShell from "@/features/layout/admin-shell";
import { Badge } from "@/components/ui/badge";
import { Alert, AlertDescription } from "@/components/ui/alert";
import {
  Table,
  TableHeader,
  TableBody,
  TableHead,
  TableRow,
  TableCell,
} from "@/components/ui/table";
import Login from "@/features/auth/login-form";
import CatalogPage from "@/features/master/catalog-page";
import MasterData from "@/features/master/master-data-form";
import { can, type Principal } from "@/lib/access";
import UsersPage from "@/features/access/users-page";
import RolesPage from "@/features/access/roles-page";
import ActivityLog from "@/features/audit/activity-log";
import PasswordForm from "@/features/auth/password-form";
type Dashboard = OperationalMetrics & {
  counts: {
    today: number;
    loading: number;
    waiting_weigh: number;
    exited: number;
  };
  daily: { date: string; total: number }[];
};
export default function DashboardScreen() {
  const [signed, setSigned] = useState<boolean | null>(null);
  const [user, setUser] = useState<Principal | null>(null);
  const [dashboard, setDashboard] = useState<Dashboard | null>(null);
  const [visits, setVisits] = useState<Visit[]>([]);
  const [total, setTotal] = useState(0);
  const [page, setPage] = useState(1);
  const [q, setQ] = useState("");
  const [status, setStatus] = useState("");
  const [error, setError] = useState("");
  const [selected, setSelected] = useState<Visit | null>(null);
  const [size, setSize] = useState(50);
  const [sort, setSort] = useState("created_at");
  const [order, setOrder] = useState("desc");
  const [audit, setAudit] = useState<string>("");
  const pathname = usePathname();
  const router = useRouter();
  const tab = pathname.split("/")[2] || "monitor";
  const pollDashboard = tab === "monitor";
  const pollVisits =
    pollDashboard || (tab === "operations" && !pathname.split("/")[3]);
  const principal = useRef<{ user: Principal; checkedAt: number } | null>(null);
  const setTab = (next: string) =>
    router.push(next === "monitor" ? "/" : `/admin/${next}`);
  const [loggingOut, setLoggingOut] = useState(false);
  const today = new Date().toLocaleDateString("en-CA", {
    timeZone: "Asia/Jakarta",
  });
  const [from, setFrom] = useState(today);
  const [to, setTo] = useState(today);
  useEffect(() => {
    api<Principal>("/me")
      .then((me) => {
        principal.current = { user: me, checkedAt: Date.now() };
        setUser(me);
        setSigned(true);
      })
      .catch(() => setSigned(false));
  }, []);
  const refresh = useCallback(
    async (refreshPrincipal = true) => {
      try {
        let current = principal.current?.user;
        if (
          !current ||
          refreshPrincipal ||
          Date.now() - (principal.current?.checkedAt ?? 0) >= 60000
        ) {
          current = await api<Principal>("/me");
          principal.current = { user: current, checkedAt: Date.now() };
          setUser(current);
        }
        const [d, v] = await Promise.all([
          pollDashboard && can(current, "dashboard.read")
            ? api<Dashboard>("/admin/dashboard")
            : Promise.resolve(null),
          pollVisits &&
          (can(current, "visits.read") || can(current, "visits.read.own"))
            ? apiPage<Visit>(
                `/visits?q=${encodeURIComponent(q)}${status ? `&status=${status}` : ""}&page=${page}&per_page=${size}&sort_by=${sort}&order=${order}`,
              )
            : Promise.resolve({ data: [], meta: { total: 0 } }),
        ]);
        setDashboard(d);
        setVisits(v.data);
        setTotal(v.meta.total);
        setError("");
      } catch (e) {
        if (e instanceof ApiError && e.status === 401) {
          clearCatalogCache();
          principal.current = null;
          setSigned(false);
          setUser(null);
          return;
        }
        setError((e as Error).message);
      }
    },
    [q, status, page, size, sort, order, pollDashboard, pollVisits],
  );
  const poll = useCallback(() => refresh(false), [refresh]);
  useVisiblePolling(poll, signed === true, pollVisits ? 10000 : 60000);
  if (signed === null)
    return (
      <main
        className="flex min-h-svh items-center justify-center gap-2 bg-muted text-sm text-muted-foreground"
        aria-live="polite"
      >
        <LoaderCircle className="size-4 animate-spin" />
        Memuat sesi…
      </main>
    );
  if (!signed)
    return (
      <Login
        done={(me) => {
          clearCatalogCache();
          setSelected(null);
          setAudit("");
          setVisits([]);
          setDashboard(null);
          principal.current = { user: me, checkedAt: Date.now() };
          setUser(me);
          setSigned(true);
          if (me.driver_session_id) router.push("/admin/registration");
          else if (me.phone && pathname === "/")
            router.push("/admin/operations");
        }}
      />
    );
  const counts = dashboard?.counts;
  const stats = [
    { label: "Kendaraan hari ini", value: counts?.today, icon: Truck },
    { label: "Sedang muat", value: counts?.loading, icon: Warehouse },
    { label: "Menunggu timbang", value: counts?.waiting_weigh, icon: Scale },
    { label: "Keluar hari ini", value: counts?.exited, icon: ArrowUpRight },
  ];
  return (
    <AdminShell
      user={user}
      tab={tab}
      onNavigate={setTab}
      loggingOut={loggingOut}
      onLogout={async () => {
        if (loggingOut) return;
        setLoggingOut(true);
        try {
          await api("/auth/logout", {});
          clearCatalogCache();
          principal.current = null;
          setUser(null);
          setSelected(null);
          setVisits([]);
          setDashboard(null);
          setAudit("");
          setSigned(false);
        } catch (e) {
          setError((e as Error).message);
        } finally {
          setLoggingOut(false);
        }
      }}
    >
      <main
        id="main-content"
        tabIndex={-1}
        className="flex min-w-0 flex-1 flex-col gap-6 p-4 outline-none md:p-6"
      >
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div>
            <p className="mb-1 text-sm text-muted-foreground">
              Kendali operasional
            </p>
            <h1 className="text-2xl font-semibold tracking-tight">
              {tab === "vehicles"
                ? "Kendaraan & QR"
                : tab === "trash"
                  ? "Sampah"
                  : tab === "whatsapp"
                    ? "Koneksi WhatsApp"
                    : tab === "operations"
                      ? "Operasional kendaraan"
                      : tab === "registration"
                        ? "Registrasi kendaraan"
                        : tab === "monitor"
                          ? "Aktivitas lapangan"
                          : tab === "audit"
                            ? "Audit aktivitas sistem"
                            : tab === "password"
                              ? "Keamanan akun"
                              : tab === "users"
                                ? "Manajemen users"
                                : tab === "roles"
                                  ? "Manajemen roles"
                                  : "Master data"}
            </h1>
            <p className="mt-1 text-sm text-muted-foreground">
              {tab === "vehicles"
                ? "Kendaraan & QR"
                : tab === "trash"
                  ? "Sampah"
                  : tab === "whatsapp"
                    ? "Integrasi WhatsApp opsional. Login supir tidak memakai OTP."
                    : tab === "operations"
                      ? "Jalankan proses muat, timbang, dan keluar sesuai akses Anda."
                      : tab === "registration"
                        ? "Daftarkan identitas kendaraan untuk memperoleh QR tetap."
                        : tab === "monitor"
                          ? "Pergerakan kendaraan, dari antrian hingga gerbang keluar."
                          : tab === "audit"
                            ? "Telusuri aktivitas pengguna dan riwayat perubahan data."
                            : tab === "password"
                              ? "Perbarui password untuk menjaga akses akun Anda."
                              : tab === "users"
                                ? "Kelola akun, status, role, dan permission langsung pengguna."
                                : tab === "roles"
                                  ? "Kelola role beserta kumpulan permissions yang diberikan."
                                  : "Kelola referensi barang, ekspedisi, dan tipe mobil."}
            </p>
          </div>
          {tab === "monitor" && (
            <Badge variant="outline" className="gap-2 py-1.5">
              <span className="size-1.5 rounded-full bg-emerald-500" />
              Pembaruan setiap 10 detik
            </Badge>
          )}
        </div>
        {error && (
          <Alert variant="destructive">
            <AlertDescription>{error}</AlertDescription>
          </Alert>
        )}
        {["vehicles", "operations"].includes(tab) &&
        pathname.split("/")[4] === "edit" ? (
          user && (
            <IdentityEdit
              key={pathname}
              user={user}
              resource={tab === "vehicles" ? "vehicles" : "visits"}
              id={pathname.split("/")[3]}
            />
          )
        ) : tab === "vehicles" ? (
          user && (
            <VehiclesPage
              key={`${user.driver_session_id || user.user_id}:${pathname}`}
              user={user}
              qr={pathname.split("/")[3]}
            />
          )
        ) : tab === "trash" ? (
          user && can(user, "trash.read") ? (
            <TrashPage user={user} onChange={() => void refresh()} />
          ) : (
            <p>Akses Sampah tidak tersedia.</p>
          )
        ) : tab === "whatsapp" ? (
          can(user, "whatsapp.manage") ? (
            <WhatsAppConnection />
          ) : (
            <p>Akses pengelolaan WhatsApp tidak tersedia.</p>
          )
        ) : tab === "registration" ? (
          user && <Registration user={user} />
        ) : tab === "operations" && pathname.split("/")[3] ? (
          user && (
            <VisitWorkspace
              key={`${user.driver_session_id || user.user_id}:${pathname}`}
              id={pathname.split("/")[3]}
              user={user}
            />
          )
        ) : tab === "audit" ? (
          can(user, "audit.read") ? (
            <ActivityLog />
          ) : (
            <p>Akses audit tidak tersedia.</p>
          )
        ) : tab === "password" ? (
          <PasswordForm
            done={() => {
              principal.current = null;
              setSigned(false);
              setUser(null);
            }}
          />
        ) : ["users", "roles"].includes(tab) ? (
          can(user, "access.manage") ? (
            tab === "users" ? (
              <UsersPage user={user} onChange={() => void refresh()} />
            ) : (
              <RolesPage onChange={() => void refresh()} />
            )
          ) : (
            <p>Akses pengelolaan user tidak tersedia.</p>
          )
        ) : ["items", "expeditions", "vehicle-types"].includes(tab) ? (
          can(user, `${tab.replace("-", "_")}.manage`) ? (
            <CatalogPage
              key={tab}
              kind={tab as "items" | "expeditions" | "vehicle-types"}
              onChange={() => void refresh()}
            />
          ) : (
            <p>Akses master data tidak tersedia.</p>
          )
        ) : tab === "master" ? (
          <MasterData permissions={user?.permissions ?? []} />
        ) : (
          <>
            {tab === "operations" &&
              (can(user, "visits.read") || can(user, "visits.read.own")) && (
                <QRLookup />
              )}
            {(can(user, "vehicles.manage") ||
              (can(user, "visits.create") && !!user?.phone)) && (
              <Button
                className="self-start"
                onClick={() => router.push("/admin/registration")}
              >
                Daftarkan kendaraan
              </Button>
            )}
            {tab !== "operations" && can(user, "dashboard.read") && (
              <>
                <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                  {stats.map((s) => (
                    <Card key={s.label}>
                      <CardContent>
                        <div className="mb-5 flex items-center justify-between text-sm text-muted-foreground">
                          {s.label}
                          <s.icon size={20} className="text-primary" />
                        </div>
                        <p className="text-4xl font-semibold">
                          {s.value ?? "—"}
                        </p>
                      </CardContent>
                    </Card>
                  ))}
                </div>
                <Card>
                  <CardHeader>
                    <CardTitle>Volume kedatangan</CardTitle>
                    <p className="text-sm text-muted-foreground">
                      7 hari terakhir
                    </p>
                  </CardHeader>
                  <CardContent>
                    <div
                      className="flex h-40 items-end gap-4"
                      role="img"
                      aria-label="Grafik kedatangan tujuh hari"
                    >
                      {dashboard?.daily.map((day) => (
                        <div
                          key={day.date}
                          className="flex h-full flex-1 flex-col items-center justify-end gap-2"
                        >
                          <span className="text-xs">{day.total}</span>
                          <div
                            className="w-full max-w-20 rounded-t bg-primary/85"
                            style={{
                              height: `${Math.max(2, (day.total / Math.max(1, ...dashboard.daily.map((d) => d.total))) * 100)}px`,
                            }}
                          />
                          <span className="text-xs text-muted-foreground">
                            {day.date.slice(5)}
                          </span>
                        </div>
                      ))}
                    </div>
                  </CardContent>
                </Card>
                {dashboard && <OperationalCharts data={dashboard} />}
              </>
            )}
            {(can(user, "visits.read") || can(user, "visits.read.own")) && (
              <Card>
                <CardHeader>
                  <div className="flex flex-wrap items-center justify-between gap-4">
                    <CardTitle>
                      Antrian kendaraan{" "}
                      <span className="text-sm font-normal text-muted-foreground">
                        ({total})
                      </span>
                    </CardTitle>
                    <div className="flex w-full flex-col gap-2 sm:w-auto sm:flex-row sm:flex-wrap">
                      <div className="relative min-w-0 flex-1">
                        <Search
                          size={16}
                          className="absolute left-3 top-2.5 text-muted-foreground"
                        />
                        <Input
                          aria-label="Cari nopol"
                          className="pl-9"
                          placeholder="Cari nopol…"
                          value={q}
                          onChange={(e) => {
                            setQ(e.target.value);
                            setPage(1);
                          }}
                        />
                      </div>
                      <select
                        aria-label="Filter status"
                        value={status}
                        onChange={(e) => {
                          setStatus(e.target.value);
                          setPage(1);
                        }}
                      >
                        <option value="">Semua status</option>
                        {Object.entries(statuses).map(([v, label]) => (
                          <option key={v} value={v}>
                            {label}
                          </option>
                        ))}
                      </select>
                      <label>
                        Urutkan
                        <select
                          aria-label="Urutkan antrian"
                          value={sort}
                          onChange={(e) => {
                            setSort(e.target.value);
                            setPage(1);
                          }}
                        >
                          <option value="created_at">Waktu daftar</option>
                          <option value="queue_number">Nomor antrian</option>
                          <option value="plate">Nomor polisi</option>
                          <option value="driver_name">Supir</option>
                          <option value="status">Status</option>
                        </select>
                      </label>
                      <label>
                        Arah
                        <select
                          aria-label="Arah urutan antrian"
                          value={order}
                          onChange={(e) => {
                            setOrder(e.target.value);
                            setPage(1);
                          }}
                        >
                          <option value="asc">Naik</option>
                          <option value="desc">Turun</option>
                        </select>
                      </label>
                      <label>
                        Per halaman
                        <select
                          aria-label="Jumlah antrian per halaman"
                          value={size}
                          onChange={(e) => {
                            setSize(Number(e.target.value));
                            setPage(1);
                          }}
                        >
                          {[10, 25, 50, 100].map((value) => (
                            <option key={value} value={value}>
                              {value}
                            </option>
                          ))}
                        </select>
                      </label>
                    </div>
                  </div>
                </CardHeader>
                <CardContent>
                  <div className="overflow-x-auto">
                    <Table
                      aria-label="Antrian kendaraan"
                      className="w-full text-sm"
                    >
                      <TableHeader>
                        <TableRow>
                          <TableHead>No.</TableHead>
                          <TableHead>Antrian</TableHead>
                          <TableHead>Kendaraan</TableHead>
                          <TableHead>Supir</TableHead>
                          <TableHead>Ekspedisi</TableHead>
                          <TableHead>Status</TableHead>
                          <TableHead>Aksi</TableHead>
                        </TableRow>
                      </TableHeader>
                      <TableBody>
                        {visits.map((v, index) => (
                          <TableRow key={v.id}>
                            <TableCell>
                              {(page - 1) * size + index + 1}
                            </TableCell>
                            <TableCell className="font-mono text-primary">
                              {v.queue_number}
                            </TableCell>
                            <TableCell className="font-semibold">
                              {formatPlate(v.vehicle.plate)}
                            </TableCell>
                            <TableCell>{v.driver_name}</TableCell>
                            <TableCell>{v.expedition.name}</TableCell>
                            <TableCell>
                              <Badge variant="secondary">
                                {v.outcome === "cancelled"
                                  ? "Keluar · batal muat"
                                  : statuses[v.status]}
                              </Badge>
                            </TableCell>
                            <TableCell>
                              <ManagementMenu
                                user={user}
                                resource="visits"
                                id={v.id}
                                onDeleted={() => void refresh()}
                                label={v.queue_number}
                                actions={[
                                  {
                                    label: "Proses kendaraan",
                                    icon: Play,
                                    href: `/admin/operations/${v.id}`,
                                  },
                                  {
                                    label: "Detail",
                                    icon: Eye,
                                    onSelect: async () => {
                                      try {
                                        setSelected(
                                          await api<Visit>(`/visits/${v.id}`),
                                        );
                                        setAudit("");
                                      } catch (e) {
                                        setError((e as Error).message);
                                      }
                                    },
                                  },
                                ]}
                              />
                            </TableCell>
                          </TableRow>
                        ))}
                      </TableBody>
                    </Table>
                    {visits.length === 0 && (
                      <p className="py-10 text-center text-muted-foreground">
                        Belum ada kendaraan sesuai filter.
                      </p>
                    )}
                  </div>
                  <div className="mt-4 flex items-center justify-end gap-3">
                    <Button
                      variant="outline"
                      disabled={page === 1}
                      onClick={() => setPage(page - 1)}
                    >
                      Sebelumnya
                    </Button>
                    <span className="text-sm">Halaman {page}</span>
                    <Button
                      variant="outline"
                      disabled={page * size >= total}
                      onClick={() => setPage(page + 1)}
                    >
                      Berikutnya
                    </Button>
                  </div>
                </CardContent>
              </Card>
            )}
            {can(user, "reports.export") && (
              <Card>
                <CardHeader>
                  <CardTitle>Laporan Excel</CardTitle>
                </CardHeader>
                <CardContent>
                  <div className="flex flex-wrap items-end gap-3">
                    <label>
                      Dari
                      <Input
                        type="date"
                        value={from}
                        onChange={(e) => setFrom(e.target.value)}
                      />
                    </label>
                    <label>
                      Sampai
                      <Input
                        type="date"
                        value={to}
                        onChange={(e) => setTo(e.target.value)}
                      />
                    </label>
                    <Button
                      onClick={async () => {
                        try {
                          const res = await fetch(
                            `/api/v1/admin/report.xlsx?from=${from}&to=${to}`,
                          );
                          if (!res.ok) {
                            const e = await res.json();
                            throw new Error(e.message);
                          }
                          const url = URL.createObjectURL(await res.blob());
                          const a = document.createElement("a");
                          a.href = url;
                          a.download = "mini-erp.xlsx";
                          a.click();
                          setTimeout(() => URL.revokeObjectURL(url), 1000);
                        } catch (e) {
                          setError((e as Error).message);
                        }
                      }}
                    >
                      <Download size={16} />
                      Unduh laporan
                    </Button>
                  </div>
                  <p className="mt-3 text-xs text-muted-foreground">
                    Maksimal 31 hari berdasarkan waktu registrasi.
                  </p>
                </CardContent>
              </Card>
            )}
            {user?.permissions.length === 0 && (
              <p>
                Belum ada permission untuk akun ini. Hubungi pengelola akses.
              </p>
            )}
            {selected &&
              (can(user, "visits.read") ||
                (can(user, "visits.read.own") &&
                  (user?.driver_session_id
                    ? selected.driver_session_id === user.driver_session_id
                    : !!user?.phone && selected.phone === user.phone))) && (
                <DetailDialog
                  open
                  onClose={() => setSelected(null)}
                  title={`${selected.queue_number} · ${formatPlate(selected.vehicle.plate)}`}
                  description="Detail kendaraan, muatan, dan proses operasional."
                >
                  <p>
                    {selected.driver_name} · {selected.expedition.name} ·{" "}
                    {selected.outcome === "cancelled"
                      ? "Keluar · batal muat"
                      : statuses[selected.status]}
                  </p>
                  <p>
                    Kontak supir:{" "}
                    <a
                      className="text-primary underline"
                      href={`tel:${selected.phone}`}
                    >
                      {selected.phone}
                    </a>
                  </p>
                  {selected.cancellation && (
                    <p className="rounded border p-3">
                      Batal muat: {selected.cancellation.reason} · Pengaju:{" "}
                      {selected.cancellation.requester_name}. Detail pemeriksaan
                      dan pengembalian tersedia pada proses kendaraan.
                    </p>
                  )}
                  {(selected.vehicle_type_name_at_load ||
                    selected.vehicle_type?.name) && (
                    <p>
                      Tipe mobil:{" "}
                      {selected.vehicle_type_name_at_load ||
                        selected.vehicle_type?.name}
                    </p>
                  )}
                  {selected.loads?.map((l) => (
                    <p key={l.id}>
                      {l.item.name}: {l.qty} {l.unit}
                    </p>
                  ))}
                  <WeightComparisonPanel
                    comparison={selected.weight_comparison}
                  />
                  {selected.weighing && (
                    <dl className="grid gap-2 sm:grid-cols-3">
                      <div>
                        <dt>Berat kosong</dt>
                        <dd>{weightText(selected.weighing.empty_weight)}</dd>
                      </div>
                      <div>
                        <dt>Berat isi</dt>
                        <dd>{weightText(selected.weighing.loaded_weight)}</dd>
                      </div>
                      <div>
                        <dt>Netto</dt>
                        <dd>{weightText(selected.weighing.net_weight)}</dd>
                      </div>
                    </dl>
                  )}
                  {selected.gate_out && (
                    <p>
                      Keluar:{" "}
                      {new Date(selected.gate_out.created_at).toLocaleString(
                        "id-ID",
                        { timeZone: "Asia/Jakarta" },
                      )}{" "}
                      · Satpam {selected.gate_out.user_name}
                    </p>
                  )}
                  {can(user, "audit.read") && (
                    <Button
                      variant="outline"
                      onClick={() => setAudit(selected.id)}
                    >
                      Lihat audit
                    </Button>
                  )}
                  {can(user, "audit.read") && audit && (
                    <VisitHistory key={selected.id} id={selected.id} />
                  )}
                </DetailDialog>
              )}
          </>
        )}
      </main>
    </AdminShell>
  );
}
