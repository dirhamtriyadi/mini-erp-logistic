"use client";
import { useState } from "react";
import { useForm, useWatch } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { api } from "@/lib/api";
import type { Role } from "@/lib/access";
import ResourcePage from "./resource-page";
import {
  Checks,
  FormError,
  PermissionNames,
  useAccessOptions,
} from "./form-parts";
import { Input } from "@/components/ui/input";
import { Button } from "@/components/ui/button";
const schema = z.object({
  name: z.string().trim().min(2, "Minimal 2 karakter").max(80),
  permission_ids: z.array(z.number()).max(200),
});
function RoleForm({ row, saved }: { row: Role | null; saved: () => void }) {
  const options = useAccessOptions();
  const [error, setError] = useState("");
  const form = useForm<z.infer<typeof schema>>({
    resolver: zodResolver(schema),
    defaultValues: {
      name: row?.name ?? "",
      permission_ids: row?.permissions?.map((p) => p.id) ?? [],
    },
  });
  const permissionIDs = useWatch({
    control: form.control,
    name: "permission_ids",
  });
  return (
    <form
      className="grid max-w-2xl gap-4"
      onSubmit={form.handleSubmit(async (values) => {
        setError("");
        try {
          await api(
            row ? `/admin/roles/${row.id}` : "/admin/roles",
            values,
            row ? "PUT" : "POST",
          );
          saved();
        } catch (e) {
          setError((e as Error).message);
        }
      })}
    >
      <FormError message={error || options.error} />
      <label>
        Nama role
        <Input aria-label="Nama role" {...form.register("name")} />
        <span className="text-destructive">
          {form.formState.errors.name?.message}
        </span>
      </label>
      {options.loading ? (
        <p>Memuat permissions…</p>
      ) : (
        <Checks
          label="Permissions role"
          options={options.permissions.map((p) => ({
            id: p.id,
            label: `${p.name} (${p.key})`,
          }))}
          selected={permissionIDs}
          change={(ids) => form.setValue("permission_ids", ids)}
        />
      )}
      <span className="text-sm text-destructive">
        {form.formState.errors.permission_ids?.message}
      </span>
      <Button
        disabled={
          form.formState.isSubmitting || options.loading || !!options.error
        }
      >
        Simpan role
      </Button>
    </form>
  );
}
export default function RolesPage({ onChange }: { onChange: () => void }) {
  return (
    <ResourcePage<Role>
      resource="roles"
      label="Roles"
      onChange={onChange}
      sortFields={[
        { value: "id", label: "ID" },
        { value: "name", label: "Nama" },
      ]}
      columns={[
        { label: "Nama", render: (r) => r.name },
        {
          label: "Permissions",
          render: (r) => `${r.permissions?.length ?? 0} permission`,
        },
      ]}
      detail={(r) => (
        <div className="space-y-3">
          <p className="font-semibold">{r.name}</p>
          <p>Permissions role</p>
          <PermissionNames permissions={r.permissions ?? []} />
        </div>
      )}
      editor={(row, saved) => (
        <RoleForm key={row?.id ?? "new"} row={row} saved={saved} />
      )}
      deleteDescription="Pindahkan role ini ke Sampah? Akses dari role berhenti berlaku hingga dipulihkan. Permission langsung tetap berlaku. Role bawaan registrasi supir tidak dapat dihapus."
    />
  );
}
