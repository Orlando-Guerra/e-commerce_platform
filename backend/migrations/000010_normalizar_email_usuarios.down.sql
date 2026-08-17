-- No hay forma de deshacer esto: convertir a minúsculas no es
-- reversible (se perdió la combinación original de mayúsculas). Se deja
-- como no-operación a propósito — revertir esta migración no debería
-- "romper" nada, porque el email en minúsculas sigue siendo un email
-- válido y funcional.
SELECT 1;
