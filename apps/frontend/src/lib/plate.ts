export function normalizePlate(value: string): string {
  return value.replace(/[\s-]/g, "").toUpperCase();
}

export function formatPlate(value: string): string {
  const match = /^([A-Z]{1,2})([0-9]{1,4})([A-Z]{0,3})$/.exec(
    normalizePlate(value),
  );
  return match
    ? match.slice(1).filter(Boolean).join("-")
    : value.trim().toUpperCase();
}
