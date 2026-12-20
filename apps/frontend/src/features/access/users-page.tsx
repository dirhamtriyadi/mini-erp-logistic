"use client";
import { useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api } from "@/lib/api";
import { can, type Principal, type ManagedUser } from "@/lib/access";
import { KeyRound } from "lucide-react";
import ResetPasswordDialog from "./reset-password-dialog";
import ResourcePage from "./resource-page";
import {
  Checks,
  FormError,
  PermissionNames,
  useAccessOptions,
} from "./form-parts";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
import { Badge } from "@/components/ui/badge";
const profileSchema = z.object({
  name: z.string().trim().min(2, "Minimal 2 karakter").max(100),
  active: z.boolean(),
});
const accessSchema = z.object({
  role_ids: z.array(z.number()).max(100),
  permission_ids: z.array(z.number()).max(200),
});
const createSchema = z.object({
  name: profileSchema.shape.name,
  username: z
    .string()
    .trim()
    .min(3)
    .max(100)
    .regex(
      /^[a-zA-Z0-9_.-]+$/,
      "Gunakan huruf, angka, titik, garis bawah atau tanda minus",
    ),
  password: z
    .string()
    .min(8, "Password minimal 8 karakter")
    .max(72)
    .refine(
      (v) => new TextEncoder().encode(v).length <= 72,
      "Password maksimal 72 byte",
    ),
  ...accessSchema.shape,
});
function UserForm({
  row,
  saved,
}: {
  row: ManagedUser | null;
  saved: () => void;
}) {
  const options = useAccessOptions(true);
  const [error, setError] = useState("");
  const create = useForm<z.infer<typeof createSchema>>({
    resolver: zodResolver(createSchema),
    defaultValues: {
      name: "",
      username: "",
      password: "",
      role_ids: [],
      permission_ids: [],
    },
  });
  const profile = useForm<z.infer<typeof profileSchema>>({
    resolver: zodResolver(profileSchema),
    defaultValues: { name: row?.name ?? "", active: row?.active ?? true },
  });
  const access = useForm<z.infer<typeof accessSchema>>({
    resolver: zodResolver(accessSchema),
    defaultValues: {
      role_ids: row?.roles?.map((r) => r.id) ?? [],
      permission_ids: row?.direct_permissions?.map((p) => p.id) ?? [],
    },
  });
  const createRoleIDs = useWatch({ control: create.control, name: "role_ids" });
  const createPermissionIDs = useWatch({
    control: create.control,
    name: "permission_ids",
  });
  const editRoleIDs = useWatch({ control: access.control, name: "role_ids" });
  const editPermissionIDs = useWatch({
    control: access.control,
    name: "permission_ids",
  });
  const roleIDs = row ? editRoleIDs : createRoleIDs;
  const permissionIDs = row ? editPermissionIDs : createPermissionIDs;
  const effective = [
    ...new Set([
      ...options.roles
        .filter((r) => roleIDs.includes(r.id))
        .flatMap((r) => (r.permissions ?? []).map((p) => p.key)),
      ...options.permissions
        .filter((p) => permissionIDs.includes(p.id))
        .map((p) => p.key),
    ]),
  ].sort();
  const assignments = (
    <>
      <Checks
        label="Roles (opsional)"
        options={options.roles.map((r) => ({ id: r.id, label: r.name }))}
        selected={roleIDs}
        change={(ids) =>
          row
            ? access.setValue("role_ids", ids)
            : create.setValue("role_ids", ids)
        }
      />
      <Checks
        label="Permissions langsung (opsional)"
        options={options.permissions.map((p) => ({
          id: p.id,
          label: `${p.name} (${p.key})`,
        }))}
        selected={permissionIDs}
        change={(ids) =>
          row
            ? access.setValue("permission_ids", ids)
            : create.setValue("permission_ids", ids)
        }
      />
      <details className="rounded-lg border bg-background p-3 text-sm">
        <summary className="cursor-pointer font-medium">
          Ringkasan akses efektif · {effective.length} permission
        </summary>
        <p className="mt-2 text-muted-foreground">
          Permission dari role tetap berlaku ketika permission langsung dihapus.
        </p>
        <div className="mt-3 flex flex-wrap gap-2">
          {effective.map((key) => (
            <Badge key={key} variant="secondary">
              {key}
            </Badge>
          ))}
          {!effective.length && "Belum ada akses."}
        </div>
      </details>
    </>
  );
  const disabled = options.loading || !!options.error;
  async function submit(path: string, body: unknown, method: string) {
    setError("");
    try {
      await api(path, body, method);
      saved();
    } catch (e) {
      setError((e as Error).message);
    }
  }
  return (
    <div className="space-y-6">
      <FormError message={error || options.error} />
      {row ? (
        <div className="grid items-start gap-6 xl:grid-cols-2">
          <form
            className="grid gap-5 rounded-xl border bg-muted/10 p-5 sm:p-6"
            onSubmit={profile.handleSubmit((values) =>
              submit(`/admin/users/${row.id}`, values, "PATCH"),
            )}
          >
            <h3 className="font-semibold">Profil user</h3>
            <p className="text-sm">Username: {row.username || "—"}</p>
            <label>
              Nama user
              <Input aria-label="Nama user" {...profile.register("name")} />
              <span className="text-destructive">
                {profile.formState.errors.name?.message}
              </span>
            </label>
            <label className="flex! items-center gap-2">
              <input type="checkbox" {...profile.register("active")} />
              Aktif
            </label>
            <Button disabled={profile.formState.isSubmitting}>
              Simpan profil
            </Button>
          </form>
          <form
            className="grid gap-5 rounded-xl border bg-muted/10 p-5 sm:p-6"
            onSubmit={access.handleSubmit((values) =>
              submit(`/admin/users/${row.id}/access`, values, "PUT"),
            )}
          >
            <h3 className="font-semibold">Akses user</h3>
            {options.loading ? <p>Memuat pilihan akses…</p> : assignments}
            <p className="text-sm text-destructive">
              {access.formState.errors.role_ids?.message ||
                access.formState.errors.permission_ids?.message}
            </p>
            <Button disabled={access.formState.isSubmitting || disabled}>
              Simpan akses
            </Button>
          </form>
        </div>
      ) : (
        <form
          className="grid gap-5 rounded-xl border bg-muted/10 p-5 sm:p-6"
          onSubmit={create.handleSubmit((values) =>
            submit("/admin/users", values, "POST"),
          )}
        >
          <div className="grid items-start gap-6 xl:grid-cols-2">
            <section className="space-y-5">
              <div>
                <h3 className="font-semibold">Informasi akun</h3>
                <p className="mt-1 text-sm text-muted-foreground">
                  Nama, username, dan password untuk login petugas.
                </p>
              </div>
              {(
                [
                  ["name", "Nama user"],
                  ["username", "Username"],
                  ["password", "Password awal"],
                ] as const
              ).map(([field, label]) => (
                <label key={field}>
                  {label}
                  <Input
                    aria-label={label}
                    type={field === "password" ? "password" : "text"}
                    autoComplete={field === "password" ? "new-password" : "off"}
                    {...create.register(field)}
                  />
                  <span className="text-destructive">
                    {create.formState.errors[field]?.message}
                  </span>
                </label>
              ))}
            </section>
            <section className="min-w-0 space-y-5 rounded-xl border bg-background p-5">
              <div>
                <h3 className="font-semibold">Role dan akses</h3>
                <p className="mt-1 text-sm text-muted-foreground">
                  Pilih beberapa role atau tambahkan permission langsung.
                </p>
              </div>
              {options.loading ? <p>Memuat pilihan akses…</p> : assignments}
            </section>
          </div>
          <p className="text-sm text-destructive">
            {create.formState.errors.role_ids?.message ||
              create.formState.errors.permission_ids?.message}
          </p>
          <Button disabled={create.formState.isSubmitting || disabled}>
            Simpan user
          </Button>
        </form>
      )}
    </div>
  );
}
export default function UsersPage({
  onChange,
  user,
}: {
  onChange: () => void;
  user: Principal | null;
}) {
  const [resetUser, setResetUser] = useState<ManagedUser | null>(null);
  const [notice, setNotice] = useState("");
  return (
    <>
      {notice && (
        <p role="status" className="rounded-lg border bg-muted/30 p-3 text-sm">
          {notice}
        </p>
      )}
      {resetUser && (
        <ResetPasswordDialog
          key={resetUser.id}
          user={resetUser}
          close={() => setResetUser(null)}
          done={() => {
            setResetUser(null);
            setNotice(
              "Password berhasil direset. Semua sesi lama pengguna telah diakhiri.",
            );
            onChange();
          }}
        />
      )}
      <ResourcePage<ManagedUser>
        extraActions={(row) =>
          can(user, "users.reset_password") && !row.username.startsWith("otp:")
            ? [
                {
                  label: "Reset password",
                  icon: KeyRound,
                  onSelect: () => {
                    setNotice("");
                    setResetUser(row);
                  },
                },
              ]
            : []
        }
        resource="users"
        label="Users"
        onChange={onChange}
        sortFields={[
          { value: "id", label: "ID" },
          { value: "name", label: "Nama" },
          { value: "username", label: "Username" },
          { value: "active", label: "Status" },
        ]}
        columns={[
          { label: "Nama", render: (u) => u.name },
          { label: "Username", render: (u) => u.username || "—" },
          {
            label: "Roles",
            render: (u) =>
              u.roles?.map((r) => r.name).join(", ") || "Tanpa role",
          },
          {
            label: "Permissions langsung",
            render: (u) => u.direct_permissions?.length ?? 0,
          },
          {
            label: "Status",
            render: (u) => (
              <Badge variant={u.active ? "secondary" : "outline"}>
                {u.active ? "Aktif" : "Nonaktif"}
              </Badge>
            ),
          },
        ]}
        detail={(u) => (
          <div className="space-y-3">
            <p className="font-semibold">
              {u.name} · {u.username || "—"}
            </p>
            <p>{u.active ? "Aktif" : "Nonaktif"}</p>
            <p>
              Roles: {u.roles?.map((r) => r.name).join(", ") || "Tanpa role"}
            </p>
            <p>Permissions langsung</p>
            <PermissionNames permissions={u.direct_permissions ?? []} />
            <p>Akses dari roles</p>
            <PermissionNames
              permissions={[
                ...new Map(
                  (u.roles ?? [])
                    .flatMap((r) => r.permissions ?? [])
                    .map((p) => [p.id, p]),
                ).values(),
              ]}
            />
          </div>
        )}
        editor={(row, saved) => (
          <UserForm key={row?.id ?? "new"} row={row} saved={saved} />
        )}
        deleteDescription="Pindahkan user ini ke Sampah? User tidak dapat login hingga dipulihkan. Riwayat aktivitas tetap disimpan."
      />
    </>
  );
}
