export type PaletteStatus = 'notVisited' | 'notAnswered' | 'answered' | 'marked' | 'answeredMarked'

/** GATE-style palette colour for one question. */
export function paletteStatus({ visited, answered, marked }: { visited: boolean; answered: boolean; marked: boolean }): PaletteStatus {
  if (marked) return answered ? 'answeredMarked' : 'marked'
  if (answered) return 'answered'
  return visited ? 'notAnswered' : 'notVisited'
}
