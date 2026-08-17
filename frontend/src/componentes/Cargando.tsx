/** Indicador de carga uniforme para toda la app — un solo lugar donde cambiar cómo se ve "cargando". */
export function Cargando({ texto = 'Cargando…' }: { texto?: string }) {
  return (
    <div className="flex items-center justify-center gap-2 py-12 text-slate-500">
      <span className="h-4 w-4 animate-spin rounded-full border-2 border-slate-300 border-t-slate-600" />
      <span>{texto}</span>
    </div>
  )
}
