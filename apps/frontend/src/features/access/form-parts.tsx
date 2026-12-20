"use client";
import { useEffect, useState } from "react";
import { apiAll } from "@/lib/api";
import { type Permission, type Role } from "@/lib/access";
import { Alert, AlertDescription } from "@/components/ui/alert";
export function FormError({ message }: { message: string }) {
  return message ? (
    <Alert variant="destructive">
      <AlertDescription>{message}</AlertDescription>
    </Alert>
  ) : null;
}
export { SearchMultiSelect as Checks } from "@/components/shared/search-multi-select";
export function useAccessOptions(includeRoles = false) {
  const [state, setState] = useState<{
    permissions: Permission[];
    roles: Role[];
    loading: boolean;
    error: string;
  }>({ permissions: [], roles: [], loading: true, error: "" });
  useEffect(() => {
    let live = true;
    Promise.all([
      apiAll<Permission>("/admin/permissions?sort_by=id&order=asc"),
      includeRoles
        ? apiAll<Role>("/admin/roles?sort_by=id&order=asc")
        : Promise.resolve([]),
    ])
      .then(([permissions, roles]) => {
        if (live) setState({ permissions, roles, loading: false, error: "" });
      })
      .catch((e) => {
        if (live)
          setState({
            permissions: [],
            roles: [],
            loading: false,
            error: e.message,
          });
      });
    return () => {
      live = false;
    };
  }, [includeRoles]);
  return state;
}
export function PermissionNames({
  permissions,
}: {
  permissions: Permission[];
}) {
  return (
    <p className="break-all text-sm">
      {permissions.map((p) => p.key).join(", ") || "Tidak ada"}
    </p>
  );
}
