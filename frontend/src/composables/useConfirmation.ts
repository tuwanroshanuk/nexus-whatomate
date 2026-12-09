import { readonly, ref } from 'vue'

const description = ref('')
let pending: ((answer: boolean) => void) | undefined

export const confirmationDescription = readonly(description)

export function finishConfirmation(answer: boolean) {
  description.value = ''
  pending?.(answer)
  pending = undefined
}

export function confirmRemoval(message: string): Promise<boolean> {
  finishConfirmation(false)
  description.value = message
  return new Promise(resolve => { pending = resolve })
}
