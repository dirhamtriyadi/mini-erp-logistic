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
const schema = z.object({
  phone: z.string().trim().min(8),
  code: z.string().regex(/^\d{6}$/, "Masukkan 6 digit OTP"),
});
function phoneNumber(value: string) {
  const phone = value.replace(/[\s-]/g, "");
  return phone.startsWith("0")
    ? `+62${phone.slice(1)}`
    : phone.startsWith("62")
      ? `+${phone}`
      : phone;
}
export default function DriverLogin({
  done,
}: {
  done: (user: Principal) => void;
}) {
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [sending, setSending] = useState(false);
  const [sentTo, setSentTo] = useState("");
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: { phone: "", code: "" },
  });
  const busy = sending || form.formState.isSubmitting;
  return (
    <form
      className="grid gap-4"
      onSubmit={form.handleSubmit(async (values) => {
        setError("");
        try {
          const phone = phoneNumber(values.phone);
          if (phone !== sentTo)
            throw new Error("Minta OTP untuk nomor ini terlebih dahulu.");
          const result = await api<{ user: Principal }>("/auth/otp/verify", {
            phone,
            code: values.code,
          });
          done(result.user);
        } catch (e) {
          setError((e as Error).message);
        }
      })}
    >
      <label>
        Nomor HP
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
      <Button
        type="button"
        variant="outline"
        disabled={busy}
        onClick={async () => {
          const phone = phoneNumber(form.getValues("phone"));
          setError("");
          setNotice("");
          if (!/^\+[1-9]\d{7,14}$/.test(phone)) {
            setError("Nomor HP tidak valid.");
            return;
          }
          setSending(true);
          try {
            const result = await api<{ message: string; dev_code?: string }>(
              "/auth/otp/request",
              { phone },
            );
            setSentTo(phone);
            setNotice(
              result.dev_code
                ? `OTP development: ${result.dev_code}`
                : result.message,
            );
          } catch (e) {
            setError((e as Error).message);
          } finally {
            setSending(false);
          }
        }}
      >
        {sending ? "Mengirim…" : "Kirim / kirim ulang OTP"}
      </Button>
      <p className="text-sm text-muted-foreground">
        OTP berlaku 5 menit. Jeda kirim ulang 60 detik.
      </p>
      {notice && (
        <p role="status" className="rounded border p-3 text-sm">
          {notice}
        </p>
      )}
      <label>
        Kode OTP
        <Input
          autoComplete="one-time-code"
          inputMode="numeric"
          maxLength={6}
          disabled={busy}
          {...form.register("code")}
        />
        <span className="text-sm text-destructive">
          {form.formState.errors.code?.message}
        </span>
      </label>
      <FormError message={error} />
      <Button disabled={busy || !sentTo}>Masuk sebagai driver</Button>
    </form>
  );
}
