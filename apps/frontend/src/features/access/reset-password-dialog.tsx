"use client";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api } from "@/lib/api";
import type { ManagedUser } from "@/lib/access";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from "@/components/ui/dialog";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { FormError } from "./form-parts";
const schema = z
  .object({
    new_password: z
      .string()
      .min(8, "Minimal 8 karakter")
      .refine(
        (v) => new TextEncoder().encode(v).length <= 72,
        "Maksimal 72 byte",
      ),
    confirm: z.string(),
  })
  .refine((v) => v.new_password === v.confirm, {
    path: ["confirm"],
    message: "Konfirmasi password berbeda",
  });
export default function ResetPasswordDialog({
  user,
  close,
  done,
}: {
  user: ManagedUser;
  close: () => void;
  done: () => void;
}) {
  const [error, setError] = useState("");
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: { new_password: "", confirm: "" },
  });
  return (
    <Dialog
      open
      onOpenChange={(open) => {
        if (!open && !form.formState.isSubmitting) close();
      }}
    >
      <DialogContent>
        <DialogHeader>
          <DialogTitle>Reset password</DialogTitle>
          <DialogDescription>
            Atur password baru untuk {user.name} ({user.username}). Semua sesi
            lama pengguna akan berakhir.
          </DialogDescription>
        </DialogHeader>
        <form
          className="space-y-4"
          onSubmit={form.handleSubmit(async (values) => {
            setError("");
            try {
              await api(`/admin/users/${user.id}/reset-password`, {
                new_password: values.new_password,
              });
              form.reset();
              done();
            } catch (e) {
              setError((e as Error).message);
            }
          })}
        >
          <FormError message={error} />
          {(
            [
              ["new_password", "Password baru"],
              ["confirm", "Ulangi password baru"],
            ] as const
          ).map(([field, label]) => (
            <label key={field} className="grid gap-2 text-sm">
              {label}
              <Input
                type="password"
                autoComplete="new-password"
                {...form.register(field)}
              />
              <span className="text-destructive">
                {form.formState.errors[field]?.message}
              </span>
            </label>
          ))}
          <p className="text-xs text-muted-foreground">
            Minimal 8 karakter. Sampaikan password baru kepada pemilik akun
            melalui saluran pribadi.
          </p>
          <div className="flex justify-end gap-2">
            <Button
              type="button"
              variant="outline"
              disabled={form.formState.isSubmitting}
              onClick={close}
            >
              Batal
            </Button>
            <Button disabled={form.formState.isSubmitting}>
              {form.formState.isSubmitting ? "Menyimpan…" : "Reset password"}
            </Button>
          </div>
        </form>
      </DialogContent>
    </Dialog>
  );
}
