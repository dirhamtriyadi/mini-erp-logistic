"use client";
// Adapted from the official shadcn/ui login-03 block (MIT).
import DriverLogin from "./driver-login";
import { ThemeToggle } from "@/components/theme-toggle";
import { useState } from "react";
import Link from "next/link";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import {
  Eye,
  EyeOff,
  GalleryVerticalEnd,
  LoaderCircle,
  CircleAlert,
} from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
} from "@/components/ui/card";
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "@/components/ui/field";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { type Principal } from "@/lib/access";
import { api } from "@/lib/api";
const loginSchema = z.object({
  username: z.string().trim().min(1, "Username wajib diisi"),
  password: z.string().min(1, "Password wajib diisi"),
});
export default function Login({ done }: { done: (user: Principal) => void }) {
  const [mode, setMode] = useState<"staff" | "driver">("staff");
  const [error, setError] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const form = useForm<z.infer<typeof loginSchema>>({
    resolver: zodResolver(loginSchema),
    defaultValues: { username: "", password: "" },
  });
  const submitting = form.formState.isSubmitting;
  return (
    <main className="flex min-h-svh flex-col items-center justify-center gap-6 bg-muted p-6 md:p-10">
      <div className="absolute right-4 top-4">
        <ThemeToggle />
      </div>
      <div className="flex w-full max-w-sm flex-col gap-6">
        <Link
          href="/"
          className="flex items-center gap-2 self-center font-semibold"
        >
          <div className="flex size-7 items-center justify-center rounded-md bg-primary text-primary-foreground">
            <GalleryVerticalEnd className="size-4" />
          </div>
          Mini ERP
        </Link>
        <div className="flex flex-col gap-6">
          <Card>
            <CardHeader className="text-center">
              <CardTitle>
                <h1 className="text-xl">Selamat datang kembali</h1>
              </CardTitle>
              <CardDescription>
                Masuk untuk mengelola operasional Mini ERP.
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div
                className="mb-5 grid grid-cols-2 gap-2"
                aria-label="Jenis login"
              >
                <Button
                  type="button"
                  variant={mode === "staff" ? "default" : "outline"}
                  disabled={submitting}
                  aria-pressed={mode === "staff"}
                  onClick={() => setMode("staff")}
                >
                  Petugas
                </Button>
                <Button
                  type="button"
                  variant={mode === "driver" ? "default" : "outline"}
                  disabled={submitting}
                  aria-pressed={mode === "driver"}
                  onClick={() => setMode("driver")}
                >
                  Driver
                </Button>
              </div>
              {mode === "driver" ? (
                <DriverLogin done={done} />
              ) : (
                <form
                  noValidate
                  onSubmit={form.handleSubmit(async (values) => {
                    setError("");
                    try {
                      const result = await api<{ user: Principal }>(
                        "/auth/login",
                        values,
                      );
                      done(result.user);
                    } catch (e) {
                      setError((e as Error).message);
                    }
                  })}
                >
                  <FieldGroup>
                    <Field data-invalid={!!form.formState.errors.username}>
                      <FieldLabel htmlFor="login-username">Username</FieldLabel>
                      <Input
                        id="login-username"
                        autoComplete="username"
                        autoCapitalize="none"
                        spellCheck={false}
                        placeholder="Masukkan username"
                        disabled={submitting}
                        aria-invalid={!!form.formState.errors.username}
                        aria-describedby={
                          form.formState.errors.username
                            ? "username-error"
                            : undefined
                        }
                        {...form.register("username")}
                      />
                      {form.formState.errors.username && (
                        <FieldError
                          id="username-error"
                          errors={[form.formState.errors.username]}
                        />
                      )}
                    </Field>
                    <Field data-invalid={!!form.formState.errors.password}>
                      <FieldLabel htmlFor="login-password">Password</FieldLabel>
                      <div className="relative">
                        <Input
                          id="login-password"
                          type={showPassword ? "text" : "password"}
                          autoComplete="current-password"
                          placeholder="Masukkan password"
                          disabled={submitting}
                          className="pr-10"
                          aria-invalid={!!form.formState.errors.password}
                          aria-describedby={
                            form.formState.errors.password
                              ? "password-error"
                              : undefined
                          }
                          {...form.register("password")}
                        />
                        <Button
                          type="button"
                          variant="ghost"
                          size="icon-sm"
                          className="absolute right-0.5 top-0.5"
                          aria-label={
                            showPassword
                              ? "Sembunyikan password"
                              : "Tampilkan password"
                          }
                          aria-pressed={showPassword}
                          disabled={submitting}
                          onClick={() => setShowPassword((v) => !v)}
                        >
                          {showPassword ? <EyeOff /> : <Eye />}
                        </Button>
                      </div>
                      {form.formState.errors.password && (
                        <FieldError
                          id="password-error"
                          errors={[form.formState.errors.password]}
                        />
                      )}
                    </Field>
                    {error && (
                      <Alert variant="destructive">
                        <CircleAlert />
                        <AlertDescription>{error}</AlertDescription>
                      </Alert>
                    )}
                    <Field>
                      <Button type="submit" disabled={submitting}>
                        {submitting && (
                          <LoaderCircle className="animate-spin" />
                        )}
                        {submitting ? "Memproses…" : "Masuk"}
                      </Button>
                      <FieldDescription className="text-center">
                        Gunakan akun yang diberikan oleh administrator.
                      </FieldDescription>
                    </Field>
                  </FieldGroup>
                </form>
              )}
            </CardContent>
          </Card>
          <FieldDescription className="px-6 text-center">
            Kendaraan, gudang, timbangan, dan gerbang dalam satu sistem.
          </FieldDescription>
        </div>
      </div>
    </main>
  );
}
