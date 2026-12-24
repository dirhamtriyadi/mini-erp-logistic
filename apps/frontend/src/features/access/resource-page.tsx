"use client";
import { useEffect, useState, useRef, type ReactNode } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Eye, Pencil, Trash2 } from "lucide-react";
import { RowActions, type Action } from "@/components/shared/row-actions";
import { DetailDialog } from "@/components/shared/detail-dialog";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
} from "@/components/ui/alert-dialog";
import ResourceEditor from "./resource-editor";
import { api, apiPage, type PageResult } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import { Alert, AlertDescription } from "@/components/ui/alert";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";
export type Column<T> = { label: string; render: (row: T) => ReactNode };
type Props<T> = {
  resource: string;
  readEndpoint?: string;
  label: string;
  columns: Column<T>[];
  sortFields: { value: string; label: string }[];
  detail: (row: T) => ReactNode;
  editor: (row: T | null, saved: () => void) => ReactNode;
  onChange: () => void;
  deleteDescription: string;
  extraActions?: (row: T) => Action[];
};
export default function ResourcePage<T extends { id: number }>({
  resource,
  readEndpoint,
  label,
  columns,
  sortFields,
  detail,
  editor,
  onChange,
  deleteDescription,
  extraActions,
}: Props<T>) {
  const pathname = usePathname();
  const isEditor = pathname.endsWith("/edit") || pathname.endsWith("/new");
  const editID = pathname.endsWith("/edit")
    ? pathname.split("/").at(-2)!
    : null;
  const [modalError, setModalError] = useState("");
  const [q, setQ] = useState("");
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(10);
  const [sort, setSort] = useState("id");
  const [order, setOrder] = useState("desc");
  const [active, setActive] = useState("");
  const [result, setResult] = useState<PageResult<T> | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [revision, setRevision] = useState(0);
  const [panel, setPanel] = useState<{
    mode: "detail" | "delete";
    row: T | null;
  } | null>(null);
  const requestVersion = useRef(0);
  function closePanel() {
    requestVersion.current++;
    setPanel(null);
  }
  const [busy, setBusy] = useState(false);
  const endpoint = `/admin/${resource}`;
  const readPath = readEndpoint ?? endpoint;
  useEffect(() => {
    if (isEditor) return;
    let cancelled = false;
    const timer = setTimeout(async () => {
      setLoading(true);
      setError("");
      try {
        const params = new URLSearchParams({
          q,
          page: String(page),
          per_page: String(size),
          sort_by: sort,
          order,
        });
        if (active) params.set("active", active);
        const data = await apiPage<T>(`${readPath}?${params}`);
        if (!cancelled) {
          if (page > 1 && data.meta.total_pages < page) {
            setPage(Math.max(1, data.meta.total_pages));
            return;
          }
          setResult(data);
        }
      } catch (e) {
        if (!cancelled) {
          setError((e as Error).message);
          setResult(null);
        }
      } finally {
        if (!cancelled) setLoading(false);
      }
    }, 250);
    return () => {
      cancelled = true;
      clearTimeout(timer);
    };
  }, [readPath, q, page, size, sort, order, active, revision, isEditor]);
  async function open(id: number, mode: "detail" | "delete") {
    const version = ++requestVersion.current;
    setBusy(true);
    setError("");
    setNotice("");
    setModalError("");
    setPanel({ mode, row: null });
    try {
      const row = await api<T>(`${readPath}/${id}`);
      if (version === requestVersion.current) setPanel({ mode, row });
    } catch (e) {
      if (version === requestVersion.current)
        setModalError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }
  function saved() {
    setPanel(null);
    setNotice("Perubahan berhasil disimpan.");
    setRevision((v) => v + 1);
    onChange();
  }
  if (isEditor)
    return (
      <ResourceEditor<T>
        key={pathname}
        resource={resource}
        readEndpoint={readPath}
        label={label}
        id={editID}
        editor={editor}
        onChange={onChange}
      />
    );
  return (
    <div className="space-y-6">
      {error && (
        <Alert variant="destructive">
          <AlertDescription>{error}</AlertDescription>
        </Alert>
      )}
      {notice && (
        <p role="status" className="text-sm text-muted-foreground">
          {notice}
        </p>
      )}
      <Card>
        <CardHeader className="flex flex-wrap items-center justify-between gap-3">
          <CardTitle>Daftar {label}</CardTitle>
          <Button asChild>
            <Link href={`/admin/${resource}/new`}>Tambah {label}</Link>
          </Button>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="flex flex-wrap items-end gap-3">
            <label className="min-w-48 flex-1">
              Pencarian
              <Input
                aria-label={`Cari ${label}`}
                placeholder={`Cari ${label.toLowerCase()}…`}
                maxLength={100}
                value={q}
                onChange={(e) => {
                  setQ(e.target.value);
                  setPage(1);
                  setLoading(true);
                }}
              />
            </label>
            <label>
              Urutkan
              <select
                aria-label="Urutkan"
                value={sort}
                onChange={(e) => {
                  setSort(e.target.value);
                  setPage(1);
                }}
              >
                {sortFields.map((f) => (
                  <option key={f.value} value={f.value}>
                    {f.label}
                  </option>
                ))}
              </select>
            </label>
            <label>
              Arah
              <select
                aria-label="Arah"
                value={order}
                onChange={(e) => {
                  setOrder(e.target.value);
                  setPage(1);
                }}
              >
                <option value="asc">Menaik</option>
                <option value="desc">Menurun</option>
              </select>
            </label>
            {["users", "items", "vehicle-types"].includes(resource) && (
              <label>
                Status
                <select
                  aria-label="Status"
                  value={active}
                  onChange={(e) => {
                    setActive(e.target.value);
                    setPage(1);
                  }}
                >
                  <option value="">Semua</option>
                  <option value="true">Aktif</option>
                  <option value="false">Nonaktif</option>
                </select>
              </label>
            )}
            <label>
              Per halaman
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
            </label>
            <Button variant="outline" onClick={() => setRevision((v) => v + 1)}>
              Muat ulang
            </Button>
          </div>
          <Table aria-label={`Daftar ${label}`} aria-busy={loading}>
            <TableHeader>
              <TableRow>
                <TableHead className="w-16">No.</TableHead>
                {columns.map((c) => (
                  <TableHead key={c.label}>{c.label}</TableHead>
                ))}
                <TableHead>Aksi</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {loading ? (
                <TableRow>
                  <TableCell colSpan={columns.length + 2}>
                    Memuat daftar…
                  </TableCell>
                </TableRow>
              ) : !result?.data.length ? (
                <TableRow>
                  <TableCell colSpan={columns.length + 2}>
                    {error
                      ? "Daftar gagal dimuat. Klik Muat ulang untuk mencoba lagi."
                      : "Tidak ada data yang cocok."}
                  </TableCell>
                </TableRow>
              ) : (
                result.data.map((row, index) => (
                  <TableRow key={row.id}>
                    <TableCell>
                      {(result.meta.page - 1) * result.meta.per_page +
                        index +
                        1}
                    </TableCell>
                    {columns.map((c) => (
                      <TableCell key={c.label}>{c.render(row)}</TableCell>
                    ))}
                    <TableCell>
                      <RowActions
                        label={`${label} #${row.id}`}
                        disabled={busy}
                        actions={[
                          ...(extraActions?.(row) ?? []),
                          {
                            label: "Detail",
                            icon: Eye,
                            onSelect: () => open(row.id, "detail"),
                          },
                          {
                            label: "Edit",
                            icon: Pencil,
                            href: `/admin/${resource}/${row.id}/edit`,
                          },
                          {
                            label: "Hapus",
                            icon: Trash2,
                            destructive: true,
                            onSelect: () => open(row.id, "delete"),
                          },
                        ]}
                      />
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
                disabled={loading || page === 1}
                onClick={() => setPage((p) => p - 1)}
              >
                Sebelumnya
              </Button>
              <Button
                variant="outline"
                disabled={loading || !result?.meta.has_next}
                onClick={() => setPage((p) => p + 1)}
              >
                Berikutnya
              </Button>
            </div>
          </div>
        </CardContent>
      </Card>
      <DetailDialog
        open={panel?.mode === "detail"}
        onClose={closePanel}
        title={`Detail ${label}`}
        description="Informasi data yang dipilih."
      >
        {modalError ? (
          <Alert variant="destructive">
            <AlertDescription>{modalError}</AlertDescription>
          </Alert>
        ) : busy ? (
          <p role="status">Memuat detail…</p>
        ) : (
          panel?.row && detail(panel.row)
        )}
      </DetailDialog>
      <AlertDialog
        open={panel?.mode === "delete"}
        onOpenChange={(value) => {
          if (!value && !busy) setPanel(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Hapus {label}?</AlertDialogTitle>
            <AlertDialogDescription>{deleteDescription}</AlertDialogDescription>
          </AlertDialogHeader>
          {modalError && (
            <Alert variant="destructive">
              <AlertDescription>{modalError}</AlertDescription>
            </Alert>
          )}
          <div className="max-h-64 overflow-y-auto break-words">
            {panel?.mode === "delete" && panel.row && detail(panel.row)}
          </div>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={busy || !panel?.row}
              onClick={async () => {
                setBusy(true);
                setModalError("");
                try {
                  await api(
                    `${endpoint}/${panel!.row!.id}`,
                    undefined,
                    "DELETE",
                  );
                  saved();
                  setNotice("Data dipindahkan ke Sampah.");
                } catch (e) {
                  setModalError((e as Error).message);
                } finally {
                  setBusy(false);
                }
              }}
            >
              {busy ? "Memproses…" : "Konfirmasi hapus"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
