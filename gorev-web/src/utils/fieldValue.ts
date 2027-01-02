import type { Template } from '@/types';

// The value a field shows, and therefore the value the submit sends: what
// was typed, else the default the template gives the field. One expression
// for the inputs and the submit, so what is shown stays what is sent.
export function fieldValue(field: Template['fields'][number], formData: Record<string, string>): string {
  return formData[field.name] || field.default || '';
}
