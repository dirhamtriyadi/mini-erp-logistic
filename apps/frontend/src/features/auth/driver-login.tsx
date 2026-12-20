"use client";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api } from "@/lib/api";
import type { Principal } from "@/lib/access";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { FormError } from "@/features/access/form-parts";
function phoneNumber(value: string) {
  const phone = value.trim().replace(/[\s-]/g, "");
  return phone.startsWith("0")
    ? `+62${phone.slice(1)}`
    : phone.startsWith("62")
      ? `+${phone}`
      : phone;
}
const schema = z.object({
  phone: z
    .string()
    .transform(phoneNumber)
    .refine((v) => /^\+[1-9]\d{7,14}$/.test(v), "Nomor HP tidak valid"),
});
export default function DriverLogin({
  done,
}: {
  done: (user: Principal) => void;
}) {
  const [error, setError] = useState("");
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: { phone: "" },
  });
  const busy = form.formState.isSubmitting;
  return (
    <form
      className="grid gap-4"
      onSubmit={form.handleSubmit(async (values) => {
        setError("");
        try {
          const result = await api<{ user: Principal }>(
            "/auth/driver/contact",
            values,
          );
          done(result.user);
        } catch (e) {
          setError((e as Error).message);
        }
      })}
    >
      <p className="text-sm text-muted-foreground">
        Isi nomor HP yang dapat dihubungi satpam. Tidak perlu password atau kode
        OTP.
      </p>
      <label>
        Nomor HP kontak
        <Input
          autoComplete="tel"
          inputMode="tel"
          placeholder="08… atau +628…"
          disabled={busy}
          {...form.register("phone")}
        />
        <span className="text-sm text-destructive">
          {form.formState.errors.phone?.message}
        </span>
      </label>
      <FormError message={error} />
      <Button disabled={busy}>
        {busy ? "Memproses…" : "Lanjut ke registrasi"}
      </Button>
      <p className="text-xs text-muted-foreground">
        Simpan QR kunjungan sebelum keluar dari aplikasi untuk ditunjukkan
        kepada petugas.
      </p>
    </form>
  );
}
