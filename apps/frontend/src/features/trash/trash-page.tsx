"use client";
import { formatPlate } from "@/lib/plate";
import { useEffect, useState } from "react";
import { RotateCcw, Trash2 } from "lucide-react";
import { api, apiPage, type PageResult } from "@/lib/api";
import { can, type Principal } from "@/lib/access";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
} from "@/components/ui/alert-dialog";
import { RowActions } from "@/components/shared/row-actions";
import { FormError } from "@/features/access/form-parts";
import { clearCatalogCache } from "@/features/operations/catalog";
type Entry = { id: number | string; name: string; deleted_at: string };
const resources = [
  { key: "users", label: "Users", permission: "access.manage" },
  { key: "roles", label: "Roles", permission: "access.manage" },
  { key: "items", label: "Barang", permission: "items.manage" },
  { key: "expeditions", label: "Ekspedisi", permission: "expeditions.manage" },
  {
    key: "vehicle_types",
    label: "Tipe mobil",
    permission: "vehicle_types.manage",
  },
];
export default function TrashPage({
  user,
  onChange,
}: {
  user: Principal;
  onChange: () => void;
}) {
  const allowed = [
    ...resources.filter((r) => can(user, r.permission)),
    ...["vehicles", "visits"]
      .filter((r) =>
        ["delete", "restore", "purge"].some((a) => can(user, r + "." + a)),
      )
      .map((r) => ({
        key: r,
        label: r === "vehicles" ? "Kendaraan" : "Operasional",
        permission: r + ".delete",
      })),
  ];
  const [resource, setResource] = useState(allowed[0]?.key ?? "");
  const operational = ["vehicles", "visits"].includes(resource);
  const mayRestore = can(
    user,
    operational ? resource + ".restore" : "trash.restore",
  );
  const mayPurge = can(user, operational ? resource + ".purge" : "trash.purge");
  const [reason, setReason] = useState("");
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(25);
  const [sort, setSort] = useState("deleted_at");
  const [order, setOrder] = useState("desc");
  const [selected, setSelected] = useState<(number | string)[]>([]);
  const [result, setResult] = useState<PageResult<Entry> | null>(null);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [modalError, setModalError] = useState("");
  const [notice, setNotice] = useState("");
  const [revision, setRevision] = useState(0);
  const [pending, setPending] = useState<{
    action: "restore" | "purge";
    ids: (number | string)[];
    all: boolean;
  } | null>(null);
  const resourceAllowed =
    allowed.some((r) => r.key === resource) && can(user, "trash.read");
  useEffect(() => {
    if (!resourceAllowed) return;
    let live = true;
    const timer = setTimeout(async () => {
      setLoading(true);
      setError("");
      setSelected([]);
      try {
        const data = await apiPage<Entry>(
          `/admin/trash/${resource}?${new URLSearchParams({ q, page: String(page), per_page: String(size), sort_by: sort, order })}`,
        );
        if (live) {
          if (page > 1 && data.meta.total_pages < page) {
            setPage(Math.max(1, data.meta.total_pages));
            return;
          }
          setResult(
            resource === "vehicles"
              ? {
                  ...data,
                  data: data.data.map((row) => ({
                    ...row,
                    name: row.name
                      .split(" · ")
                      .map((part, i) => (i === 0 ? formatPlate(part) : part))
                      .join(" · "),
                  })),
                }
              : data,
          );
        }
      } catch (e) {
        if (live) {
          setError((e as Error).message);
          setResult(null);
        }
      } finally {
        if (live) setLoading(false);
      }
    }, 200);
    return () => {
      live = false;
      clearTimeout(timer);
    };
  }, [resource, resourceAllowed, q, page, size, sort, order, revision]);
  const changeFilters = () => {
    setPage(1);
    setLoading(true);
    setSelected([]);
    setNotice("");
  };
  const ask = (
    action: "restore" | "purge",
    ids: (number | string)[],
    all = false,
  ) => {
    setModalError("");
    setReason("");
    setPending({ action, ids, all });
  };
  if (!allowed.length || !can(user, "trash.read"))
    return <p>Akses Sampah tidak tersedia.</p>;
  const label = allowed.find((r) => r.key === resource)?.label ?? "data";
  return (
    <div className="space-y-4">
      <FormError message={error} />
      {notice && (
        <p role="status" className="rounded-lg border bg-muted/30 p-3 text-sm">
          {notice}
        </p>
      )}
      <Card>
        <CardHeader>
          <CardTitle>Sampah</CardTitle>
          <p className="text-sm text-muted-foreground">
            Pulihkan data yang terhapus atau hapus permanen data yang tidak lagi
            digunakan. Audit tetap disimpan. Hapus permanen operasional juga
            menghapus data muatan, timbang, dan gerbang terkait.
          </p>
        </CardHeader>
        <CardContent className="space-y-5">
          <fieldset disabled={busy} className="flex flex-wrap items-end gap-3">
            <label>
              Jenis data
              <select
                aria-label="Jenis data"
                value={resource}
                onChange={(e) => {
                  setResource(e.target.value);
                  changeFilters();
                }}
              >
                {allowed.map((r) => (
                  <option key={r.key} value={r.key}>
                    {r.label}
                  </option>
                ))}
              </select>
            </label>
            <label className="min-w-48 flex-1">
              Cari nama
              <Input
                value={q}
                maxLength={100}
                placeholder="Cari di Sampah…"
                onChange={(e) => {
                  setQ(e.target.value);
                  changeFilters();
                }}
              />
            </label>
            <label>
              Urutkan
              <select
                value={sort}
                onChange={(e) => {
                  setSort(e.target.value);
                  changeFilters();
                }}
              >
                <option value="deleted_at">Waktu dihapus</option>
                <option value="name">Nama</option>
                <option value="id">ID</option>
              </select>
            </label>
            <label>
              Arah
              <select
                value={order}
                onChange={(e) => {
                  setOrder(e.target.value);
                  changeFilters();
                }}
              >
                <option value="desc">Menurun</option>
                <option value="asc">Menaik</option>
              </select>
            </label>
            <label>
              Per halaman
              <select
                value={size}
                onChange={(e) => {
                  setSize(Number(e.target.value));
                  changeFilters();
                }}
              >
                {[10, 25, 50, 100].map((n) => (
                  <option key={n} value={n}>
                    {n}
                  </option>
                ))}
              </select>
            </label>
            <Button
              type="button"
              variant="outline"
              onClick={() => {
                changeFilters();
                setRevision((v) => v + 1);
              }}
            >
              Muat ulang
            </Button>
          </fieldset>
          {!resourceAllowed ? (
            <p>Akses jenis data ini sudah dicabut. Pilih jenis data lain.</p>
          ) : (
            <>
              <div className="flex flex-wrap items-center gap-2">
                <span className="mr-auto text-sm text-muted-foreground">
                  {selected.length} dipilih pada halaman ini
                </span>
                {mayRestore && (
                  <>
                    <Button
                      variant="outline"
                      disabled={busy || loading || !selected.length}
                      onClick={() => ask("restore", selected)}
                    >
                      <RotateCcw />
                      Pulihkan terpilih
                    </Button>
                    <Button
                      variant="outline"
                      disabled={busy || loading || !result?.meta.total}
                      onClick={() => ask("restore", [], true)}
                    >
                      Pulihkan semua {label}
                    </Button>
                  </>
                )}
                {mayPurge && (
                  <Button
                    variant="destructive"
                    disabled={busy || loading || !selected.length}
                    onClick={() => ask("purge", selected)}
                  >
                    <Trash2 />
                    Hapus permanen terpilih
                  </Button>
                )}
              </div>
              <Table aria-label={`Sampah ${label}`} aria-busy={loading}>
                <TableHeader>
                  <TableRow>
                    <TableHead>
                      <input
                        type="checkbox"
                        aria-label="Pilih seluruh data pada halaman ini"
                        disabled={loading || busy || !result?.data.length}
                        checked={
                          !!result?.data.length &&
                          result.data.every((r) => selected.includes(r.id))
                        }
                        onChange={(e) =>
                          setSelected(
                            e.target.checked
                              ? result!.data.map((r) => r.id)
                              : [],
                          )
                        }
                      />
                    </TableHead>
                    <TableHead>No.</TableHead>
                    <TableHead>Nama</TableHead>
                    <TableHead>Dihapus (WIB)</TableHead>
                    <TableHead>Aksi</TableHead>
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {loading ? (
                    <TableRow>
                      <TableCell colSpan={5}>Memuat…</TableCell>
                    </TableRow>
                  ) : !result?.data.length ? (
                    <TableRow>
                      <TableCell
                        colSpan={5}
                        className="py-10 text-center text-muted-foreground"
                      >
                        {error
                          ? "Daftar gagal dimuat."
                          : "Tidak ada data di Sampah sesuai pencarian."}
                      </TableCell>
                    </TableRow>
                  ) : (
                    result.data.map((row, i) => (
                      <TableRow key={row.id}>
                        <TableCell>
                          <input
                            type="checkbox"
                            aria-label={`Pilih ${row.name}`}
                            disabled={busy}
                            checked={selected.includes(row.id)}
                            onChange={(e) =>
                              setSelected((ids) =>
                                e.target.checked
                                  ? [...ids, row.id]
                                  : ids.filter((id) => id !== row.id),
                              )
                            }
                          />
                        </TableCell>
                        <TableCell>{(page - 1) * size + i + 1}</TableCell>
                        <TableCell className="font-medium">
                          {row.name}
                          <span className="ml-2 text-xs text-muted-foreground">
                            #{row.id}
                          </span>
                        </TableCell>
                        <TableCell>
                          {new Date(row.deleted_at).toLocaleString("id-ID", {
                            timeZone: "Asia/Jakarta",
                          })}
                        </TableCell>
                        <TableCell>
                          {(mayRestore || mayPurge) && (
                            <RowActions
                              label={row.name}
                              disabled={busy}
                              actions={[
                                ...(mayRestore
                                  ? [
                                      {
                                        label: "Pulihkan",
                                        icon: RotateCcw,
                                        onSelect: () =>
                                          ask("restore", [row.id]),
                                      },
                                    ]
                                  : []),
                                ...(mayPurge
                                  ? [
                                      {
                                        label: "Hapus permanen",
                                        icon: Trash2,
                                        destructive: true,
                                        onSelect: () => ask("purge", [row.id]),
                                      },
                                    ]
                                  : []),
                              ]}
                            />
                          )}
                        </TableCell>
                      </TableRow>
                    ))
                  )}
                </TableBody>
              </Table>
              <div className="flex flex-wrap items-center justify-between gap-3 text-sm">
                <span>
                  {result?.meta.total ?? 0} data · Halaman {page} dari{" "}
                  {Math.max(1, result?.meta.total_pages ?? 1)}
                </span>
                <div className="flex gap-2">
                  <Button
                    variant="outline"
                    disabled={loading || busy || page === 1}
                    onClick={() => {
                      setLoading(true);
                      setSelected([]);
                      setPage((p) => p - 1);
                    }}
                  >
                    Sebelumnya
                  </Button>
                  <Button
                    variant="outline"
                    disabled={loading || busy || !result?.meta.has_next}
                    onClick={() => {
                      setLoading(true);
                      setSelected([]);
                      setPage((p) => p + 1);
                    }}
                  >
                    Berikutnya
                  </Button>
                </div>
              </div>
            </>
          )}
        </CardContent>
      </Card>
      <AlertDialog
        open={!!pending}
        onOpenChange={(open) => {
          if (!open && !busy) setPending(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {pending?.action === "purge"
                ? "Hapus permanen?"
                : "Pulihkan data?"}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {pending?.all
                ? `Seluruh ${label} di Sampah akan dipulihkan, termasuk data di luar halaman dan pencarian saat ini.`
                : `${pending?.ids.length ?? 0} data ${label} akan ${pending?.action === "purge" ? "dihapus permanen dan tidak dapat dipulihkan" : "dipulihkan"}.`}
              {pending?.action === "purge" &&
                " Jika salah satu data masih digunakan, seluruh operasi dibatalkan."}
            </AlertDialogDescription>
          </AlertDialogHeader>
          {operational && (
            <label>
              Alasan tindakan
              <Input
                value={reason}
                onChange={(e) => setReason(e.target.value)}
                maxLength={500}
                disabled={busy}
              />
            </label>
          )}
          <FormError message={modalError} />
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
            <Button
              variant={pending?.action === "purge" ? "destructive" : "default"}
              disabled={busy || (operational && reason.trim().length < 3)}
              onClick={async () => {
                if (!pending || busy) return;
                setBusy(true);
                setModalError("");
                try {
                  const res = await api<{ affected: number }>(
                    `/admin/trash/${resource}/${pending.action}`,
                    {
                      ...(pending.all
                        ? { all: true }
                        : {
                            ids: operational
                              ? pending.ids.map(String)
                              : pending.ids,
                          }),
                      ...(operational ? { reason: reason.trim() } : {}),
                    },
                  );
                  setNotice(
                    `${res.affected} data berhasil ${pending.action === "restore" ? "dipulihkan" : "dihapus permanen"}.`,
                  );
                  setPending(null);
                  setSelected([]);
                  setLoading(true);
                  setRevision((v) => v + 1);
                  clearCatalogCache();
                  onChange();
                } catch (e) {
                  setModalError((e as Error).message);
                } finally {
                  setBusy(false);
                }
              }}
            >
              {busy ? "Memproses…" : "Konfirmasi"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
