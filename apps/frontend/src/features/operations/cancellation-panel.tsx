"use client";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { type Visit } from "@/lib/api";
import { formatPlate } from "@/lib/plate";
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
export default function CancellationPanel(props: Props) {
  const { visit, user } = props;
  const c = visit.cancellation;
  const mayCancel =
    !c?.cancelled_at &&
    !["exited", "cancelled_waiting_exit"].includes(visit.status) &&
    can(user, "visits.cancel.request");
  const mayWeigh =
    visit.status === "cancelled_waiting_exit" &&
    !!c?.cancelled_at &&
    !!c.empty_confirmed_at &&
    !c.weighed_at &&
    can(user, "weighings.create");
  const date = (value?: string) =>
    value
      ? new Date(value).toLocaleString("id-ID", { timeZone: "Asia/Jakarta" }) +
        " WIB"
      : "—";
  if (!c && !mayCancel) return null;
  return (
    <Card className="border-amber-500/40">
      <CardHeader>
        <CardTitle>
          {c?.cancelled_at ? "Batal muat tercatat" : "Batalkan muat"}
        </CardTitle>
        <p className="text-sm text-muted-foreground">
          Keputusan satpam langsung berlaku. Waktu kendaraan keluar dicatat
          terpisah saat kendaraan meninggalkan gerbang.
        </p>
      </CardHeader>
      <CardContent className="space-y-5">
        {c && (
          <dl className="grid gap-3 text-sm sm:grid-cols-2">
            <div>
              <dt>Alasan</dt>
              <dd className="font-medium">{c.reason}</dd>
            </div>
            <div>
              <dt>Petugas pembatal</dt>
              <dd>
                {c.cancelled_at
                  ? `${c.canceller_name} · ${date(c.cancelled_at)}`
                  : "Pengajuan lama: satpam perlu menetapkan pembatalan melalui formulir di bawah."}
              </dd>
            </div>
            <div>
              <dt>Pemeriksaan kosong</dt>
              <dd>
                {c.empty_confirmed_at
                  ? `${c.empty_confirmer_name} · ${date(c.empty_confirmed_at)}`
                  : "Belum dicatat"}
              </dd>
            </div>
            <div>
              <dt>Timbang kosong pembatalan</dt>
              <dd>
                {c.weighed_at
                  ? `${c.empty_weight} kg · ${c.weigher_name} · ${date(c.weighed_at)}`
                  : c.waive_weighing &&
                      visit.cancellation_weighing_required === false
                    ? "Dikecualikan oleh satpam berwenang"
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
        {mayCancel && <CancellationForm {...props} kind="cancel" />}
        {mayWeigh && <CancellationForm {...props} kind="weigh" />}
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
  kind,
}: Props & { kind: "cancel" | "weigh" }) {
  const [pending, setPending] = useState<Record<string, unknown> | null>(null);
  const schema = z
    .object({
      reason: z.string().trim().max(500),
      confirmed: z.boolean(),
      waive: z.boolean(),
      weight: z.string(),
    })
    .superRefine((v, ctx) => {
      if (kind === "cancel") {
        if (v.reason.length < 3)
          ctx.addIssue({
            code: "custom",
            path: ["reason"],
            message: "Alasan minimal 3 karakter",
          });
        if (!v.confirmed)
          ctx.addIssue({
            code: "custom",
            path: ["confirmed"],
            message: "Pemeriksaan fisik wajib dikonfirmasi",
          });
      } else if (amount(v.weight) === null)
        ctx.addIssue({
          code: "custom",
          path: ["weight"],
          message: "Berat harus positif, maksimal 3 desimal",
        });
    });
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      reason: visit.cancellation?.reason ?? "",
      confirmed: false,
      waive: false,
      weight: "",
    },
  });
  return (
    <>
      <form
        className="grid max-w-2xl gap-4"
        onSubmit={form.handleSubmit((v) =>
          setPending(
            kind === "cancel"
              ? {
                  reason: v.reason,
                  empty_confirmed: v.confirmed,
                  returns:
                    visit.loads?.map((l) => ({ load_id: l.id, qty: l.qty })) ??
                    [],
                  waive_weighing: v.waive,
                }
              : { weight: amount(v.weight) },
          ),
        )}
      >
        <fieldset disabled={disabled} className="grid gap-4">
          {kind === "weigh" ? (
            <label>
              Berat kosong aktual (kg)
              <Input inputMode="decimal" {...form.register("weight")} />
              <span className="text-destructive">
                {form.formState.errors.weight?.message}
              </span>
            </label>
          ) : (
            <>
              <label>
                Alasan batal muat
                <Input {...form.register("reason")} />
                <span className="text-destructive">
                  {form.formState.errors.reason?.message}
                </span>
              </label>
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
              {visit.cancellation_weighing_required === false &&
                can(user, "visits.cancel.waive_weighing") && (
                  <label className="flex gap-3">
                    <input type="checkbox" {...form.register("waive")} />
                    Izinkan keluar tanpa timbang kosong (jelaskan alasannya di
                    alasan pembatalan)
                  </label>
                )}
            </>
          )}
          <Button variant={kind === "cancel" ? "destructive" : "outline"}>
            {kind === "cancel" ? "Batalkan muat" : "Simpan timbang kosong"}
          </Button>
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
            <AlertDialogTitle>
              {kind === "cancel"
                ? "Batalkan muat kendaraan ini?"
                : "Simpan timbang kosong?"}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {formatPlate(visit.vehicle.plate)}.{" "}
              {kind === "cancel"
                ? "Pembatalan langsung berlaku setelah Anda menekan Ya, batalkan. Alasan, petugas, dan pengembalian muatan dicatat; tidak ada tahap persetujuan berikutnya."
                : "Berat kosong aktual dan nama petugas akan dicatat."}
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
                    kind === "cancel" ? "cancellation" : "cancellation/weigh",
                    pending,
                  ))
                ) {
                  setPending(null);
                  form.reset();
                }
              }}
            >
              {kind === "cancel" ? "Ya, batalkan" : "Simpan"}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
