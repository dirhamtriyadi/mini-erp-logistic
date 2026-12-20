"use client";
import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api } from "@/lib/api";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Card, CardHeader, CardTitle, CardContent } from "@/components/ui/card";
const schema = z
  .object({
    current_password: z.string().min(1),
    new_password: z.string().min(8, "Minimal 8 karakter").max(72),
    confirm: z.string(),
  })
  .refine((v) => v.confirm === v.new_password, {
    path: ["confirm"],
    message: "Konfirmasi password berbeda",
  });
export default function PasswordForm({ done }: { done: () => void }) {
  const [error, setError] = useState("");
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
  });
  return (
    <Card className="max-w-lg">
      <CardHeader>
        <CardTitle>Ganti password</CardTitle>
      </CardHeader>
      <CardContent>
        <form
          className="grid gap-4"
          onSubmit={form.handleSubmit(async (values) => {
            try {
              await api("/me/password", {
                current_password: values.current_password,
                new_password: values.new_password,
              });
              done();
            } catch (e) {
              setError((e as Error).message);
            }
          })}
        >
          {(
            [
              ["current_password", "Password sekarang"],
              ["new_password", "Password baru"],
              ["confirm", "Ulangi password baru"],
            ] as const
          ).map(([key, label]) => (
            <label key={key}>
              {label}
              <Input
                type="password"
                autoComplete={
                  key === "current_password"
                    ? "current-password"
                    : "new-password"
                }
                {...form.register(key)}
              />
              {form.formState.errors[key]?.message}
            </label>
          ))}
          <p className="text-sm">
            Setelah diganti, semua sesi lama berakhir. Silakan login kembali.
          </p>
          <Button disabled={form.formState.isSubmitting}>Ganti password</Button>
          {error && <p role="alert">{error}</p>}
        </form>
      </CardContent>
    </Card>
  );
}
