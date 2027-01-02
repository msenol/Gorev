import { describe, expect, it } from 'vitest';
import { fieldValue } from './fieldValue';
import type { Template } from '@/types';

type Field = Template['fields'][number];

const priority: Field = {
  name: 'priority',
  type: 'select',
  required: true,
  default: 'yuksek',
  options: ['yuksek', 'orta', 'dusuk'],
};

const title: Field = {
  name: 'title',
  type: 'text',
  required: true,
};

// The rule the create-task form lives by: what a field shows is what the
// submit sends — the typed value, else the default the template gives
const cases: {
  name: string;
  field: Field;
  formData: Record<string, string>;
  expected: string;
}[] = [
  {
    name: 'takes the value that was typed over the default',
    field: priority,
    formData: { priority: 'dusuk' },
    expected: 'dusuk',
  },
  {
    name: 'takes the default of a field left untouched',
    field: priority,
    formData: {},
    expected: 'yuksek',
  },
  {
    name: 'takes the default of a field cleared back to empty',
    field: priority,
    formData: { priority: '' },
    expected: 'yuksek',
  },
  {
    name: 'takes nothing for a field with neither a value nor a default',
    field: title,
    formData: {},
    expected: '',
  },
  {
    name: 'takes nothing for a field typed back to empty without a default',
    field: title,
    formData: { title: '' },
    expected: '',
  },
  {
    name: 'reads only its own field out of the form data',
    field: title,
    formData: { priority: 'dusuk' },
    expected: '',
  },
  {
    name: 'does not take another field value for its default',
    field: priority,
    formData: { title: 'Fix the login button' },
    expected: 'yuksek',
  },
];

describe('fieldValue', () => {
  it.each(cases)('$name', ({ field, formData, expected }) => {
    expect(fieldValue(field, formData)).toBe(expected);
  });
});
