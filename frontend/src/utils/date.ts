export const localDateKey = () => {
  const d = new Date();
  // Día operativo: inicia a las 12:00 pm.
  if (d.getHours() < 12) d.setDate(d.getDate() - 1);
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}-${String(d.getDate()).padStart(2, '0')}`;
};
