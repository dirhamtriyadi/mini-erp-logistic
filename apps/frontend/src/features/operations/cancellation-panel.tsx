"use client";
import { formatPlate } from "@/lib/plate";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { type Visit } from "@/lib/api";
import { can, type Principal } from "@/lib/access";
import { amount } from "./operation-form";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
import {
  AlertDialog,
  AlertDialogContent,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogCancel,
} from "@/components/ui/alert-dialog";
type Props = {
  visit: Visit;
  user: Principal;
  disabled: boolean;
  submit: (action: string, body: Record<string, unknown>) => Promise<boolean>;
};
export default function CancellationPanel({
  visit,
  user,
  disabled,
  submit,
}: Props) {
  const c = visit.cancellation;
  const mode = !c
    ? "request"
    : !c.empty_confirmed_at
      ? "empty"
      : !c.approved_at
        ? "approve"
        : null;
  const permission =
    mode === "request"
      ? "visits.cancel.request"
      : mode === "empty"
        ? "visits.cancel.confirm_empty"
        : "visits.cancel.approve";
  const date = (value?: string) =>
    value ? new Date(value).toLocaleString("id-ID") : "—";
  if (!c && (visit.status === "exited" || !can(user, permission))) return null;
  return (
    <Card className="border-amber-500/40">
      <CardHeader>
        <CardTitle>{c ? "Pembatalan muat" : "Tidak jadi muat?"}</CardTitle>
        <p className="text-sm text-muted-foreground">
          Pembatalan tetap memerlukan pemeriksaan kendaraan kosong, persetujuan,
          dan pencatatan keluar oleh satpam.
        </p>
      </CardHeader>
      <CardContent className="space-y-5">
        {c && (
          <dl className="grid gap-3 text-sm sm:grid-cols-2">
            <div>
              <dt>Alasan</dt>
              <dd className="font-medium">{c.reason}</dd>
              <dd>
                {c.requester_name} · {date(c.created_at)}
              </dd>
            </div>
            <div>
              <dt>Pemeriksaan kosong</dt>
              <dd>
                {c.empty_confirmed_at
                  ? `${c.empty_confirmer_name} · ${date(c.empty_confirmed_at)} · ${c.empty_note}`
                  : "Menunggu pemeriksaan satpam"}
              </dd>
            </div>
            <div>
              <dt>Persetujuan</dt>
              <dd>
                {c.approved_at
                  ? `${c.approver_name} · ${date(c.approved_at)} · ${c.approval_note}`
                  : "Menunggu persetujuan satpam"}
              </dd>
            </div>
            <div>
              <dt>Timbang kosong pembatalan</dt>
              <dd>
                {c.weighed_at
                  ? `${c.empty_weight} kg · ${c.weigher_name} · ${date(c.weighed_at)}`
                  : c.waive_weighing &&
                      visit.cancellation_weighing_required === false
                    ? "Dikecualikan oleh petugas berwenang"
                    : "Wajib ditimbang kosong sebelum keluar"}
              </dd>
            </div>
            <div>
              <dt>Muatan dikembalikan</dt>
              <dd>
                {c.returns
                  ?.map((r) => {
                    const l = visit.loads?.find((l) => l.id === r.load_id);
                    return `${l?.item.name}: ${r.qty} ${l?.unit}`;
                  })
                  .join("; ") || "Tidak ada pengembalian tercatat"}
              </dd>
            </div>
          </dl>
        )}
        {mode && visit.status !== "exited" && can(user, permission) && (
          <CancellationForm
            key={mode}
            {...{ visit, user, disabled, submit, mode }}
          />
        )}
        {c?.empty_confirmed_at &&
          !c.weighed_at &&
          visit.status !== "exited" &&
          can(user, "weighings.create") && (
            <CancellationForm
              {...{ visit, user, disabled, submit }}
              mode="weigh"
            />
          )}
        {visit.outcome === "cancelled" && (
          <p className="font-semibold">
            Selesai · kendaraan keluar tanpa muatan
          </p>
        )}
      </CardContent>
    </Card>
  );
}
function CancellationForm({
  visit,
  user,
  disabled,
  submit,
  mode,
}: Props & { mode: "request" | "empty" | "approve" | "weigh" }) {
  const [pending, setPending] = useState<Record<string, unknown> | null>(null);
  const schema = z
    .object({
      note: z.string().trim().max(500),
      confirmed: z.boolean(),
      waive: z.boolean(),
      weight: z.string(),
    })
    .superRefine((v, ctx) => {
      if (mode !== "weigh" && v.note.length < 3)
        ctx.addIssue({
          code: "custom",
          path: ["note"],
          message: "Catatan minimal 3 karakter",
        });
      if (mode === "empty" && !v.confirmed)
        ctx.addIssue({
          code: "custom",
          path: ["confirmed"],
          message: "Pemeriksaan fisik wajib dikonfirmasi",
        });
      if (mode === "weigh" && amount(v.weight) === null)
        ctx.addIssue({
          code: "custom",
          path: ["weight"],
          message: "Berat harus positif, maksimal 3 desimal",
        });
    });
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: { note: "", confirmed: false, waive: false, weight: "" },
  });
  const title = {
    request: "Ajukan batal muat",
    empty: "Konfirmasi kosong & pengembalian",
    approve: "Setujui pembatalan",
    weigh: "Simpan timbang kosong",
  }[mode];
  return (
    <>
      <form
        className="grid max-w-2xl gap-4"
        onSubmit={form.handleSubmit((v) =>
          setPending(
            mode === "request"
              ? { reason: v.note }
              : mode === "empty"
                ? {
                    note: v.note,
                    empty_confirmed: v.confirmed,
                    returns:
                      visit.loads?.map((l) => ({
                        load_id: l.id,
                        qty: l.qty,
                      })) ?? [],
                  }
                : mode === "approve"
                  ? { note: v.note, waive_weighing: v.waive }
                  : { weight: amount(v.weight) },
          ),
        )}
      >
        <fieldset disabled={disabled} className="grid gap-4">
          {mode === "weigh" ? (
            <label>
              Berat kosong aktual (kg)
              <Input inputMode="decimal" {...form.register("weight")} />
              <span className="text-destructive">
                {form.formState.errors.weight?.message}
              </span>
            </label>
          ) : (
            <label>
              {mode === "request"
                ? "Alasan batal muat"
                : "Catatan pemeriksaan / persetujuan"}
              <Input {...form.register("note")} />
              <span className="text-destructive">
                {form.formState.errors.note?.message}
              </span>
            </label>
          )}
          {mode === "empty" && (
            <>
              <ul className="text-sm">
                {visit.loads?.map((l) => (
                  <li key={l.id}>
                    Kembalikan seluruh {l.item.name}: {l.qty} {l.unit}
                  </li>
                ))}
              </ul>
              <label className="flex items-start gap-3">
                <input type="checkbox" {...form.register("confirmed")} />
                Saya sudah memeriksa kendaraan kosong dan seluruh muatan
                tercatat telah dibongkar/dikembalikan.
              </label>
              <span className="text-destructive">
                {form.formState.errors.confirmed?.message}
              </span>
            </>
          )}
          {mode === "approve" &&
            visit.cancellation_weighing_required === false &&
            can(user, "visits.cancel.waive_weighing") && (
              <label className="flex gap-3">
                <input type="checkbox" {...form.register("waive")} />
                Izinkan keluar tanpa timbang kosong (jelaskan alasannya pada
                catatan)
              </label>
            )}
          <Button variant="outline">{title}</Button>
        </fieldset>
      </form>
      <AlertDialog
        open={!!pending}
        onOpenChange={(open) => {
          if (!open && !disabled) setPending(null);
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{title}?</AlertDialogTitle>
            <AlertDialogDescription>
              {formatPlate(visit.vehicle.plate)}. Tindakan dan nama petugas
              dicatat dalam audit. Data muatan sebelumnya tetap tersimpan.
              Persetujuan pembatalan belum mencatat kendaraan keluar.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel disabled={disabled}>Kembali</AlertDialogCancel>
            <Button
              disabled={disabled}
              onClick={async () => {
                if (
                  pending &&
                  (await submit(
                    `cancellation${mode === "request" ? "" : mode === "empty" ? "/confirm-empty" : `/${mode}`}`,
                    pending,
                  ))
                ) {
                  setPending(null);
                  form.reset();
                }
              }}
            >
              Ya, konfirmasi
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
