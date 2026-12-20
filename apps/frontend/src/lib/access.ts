export type Permission = { id: number; key: string; name: string };
export type Role = { id: number; name: string; permissions: Permission[] };
export type Principal = {
  driver_session_id?: string;
  user_id: number;
  name: string;
  phone: string;
  roles: Role[];
  permissions: string[];
};
export type ManagedUser = {
  id: number;
  name: string;
  username: string;
  active: boolean;
  roles: Role[];
  direct_permissions: Permission[];
};
export const can = (user: Principal | null, key: string) =>
  user?.permissions.includes(key) ?? false;
