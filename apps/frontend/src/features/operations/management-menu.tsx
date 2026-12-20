"use client";
import { useState } from "react";
import { Pencil, Trash2 } from "lucide-react";
import { RowActions, type Action } from "@/components/shared/row-actions";
import { can, type Principal } from "@/lib/access";
import { api } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
} from "@/components/ui/alert-dialog";
export default function ManagementMenu({
  user,
  resource,
  id,
  label,
  actions = [],
  onDeleted,
}: {
  user: Principal | null;
  resource: "vehicles" | "visits";
  id: string;
  label: string;
  actions?: Action[];
  onDeleted: () => void;
}) {
  const [open, setOpen] = useState(false),
    [reason, setReason] = useState(""),
    [busy, setBusy] = useState(false),
    [error, setError] = useState("");
  const items: Action[] = [
    ...actions,
    ...(can(user, resource + ".update")
      ? [
          {
            label: "Edit",
            icon: Pencil,
            href: `/admin/${resource === "visits" ? "operations" : "vehicles"}/${id}/edit`,
          },
        ]
      : []),
    ...(can(user, resource + ".delete")
      ? [
          {
            label: "Hapus ke Sampah",
            icon: Trash2,
            destructive: true,
            onSelect: () => {
              setReason("");
              setError("");
              setOpen(true);
            },
          },
        ]
      : []),
  ];
  if (!items.length) return null;
  return (
    <>
      <RowActions label={label} actions={items} disabled={busy} />
      <AlertDialog
        open={open}
        onOpenChange={(v) => {
          if (!busy) setOpen(v);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Pindahkan ke Sampah?</AlertDialogTitle>
            <AlertDialogDescription>
              {label}. Data dapat dipulihkan dari Sampah. Penghapusan transaksi
              bukan pencatatan kendaraan keluar. Riwayat audit tetap disimpan.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <label>
            Alasan penghapusan
            <Input
              value={reason}
              onChange={(e) => setReason(e.target.value)}
              maxLength={500}
              disabled={busy}
            />
          </label>
          {error && (
            <p role="alert" className="text-destructive">
              {error}
            </p>
          )}
          <AlertDialogFooter>
            <AlertDialogCancel disabled={busy}>Batal</AlertDialogCancel>
            <Button
              variant="destructive"
              disabled={busy || reason.trim().length < 3}
              onClick={async () => {
                setBusy(true);
                try {
                  await api(
                    `/${resource}/${id}`,
                    { reason: reason.trim() },
                    "DELETE",
                  );
                  setOpen(false);
                  onDeleted();
                } catch (e) {
                  setError((e as Error).message);
                } finally {
                  setBusy(false);
                }
              }}
            >
              {busy ? "Memproses…" : "Hapus ke Sampah"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
