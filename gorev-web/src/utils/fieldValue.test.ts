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
describe('fieldValue', () => {
  it('takes the value that was typed over the default', () => {
    expect(fieldValue(priority, { priority: 'dusuk' })).toBe('dusuk');
  });

  it('takes the default of a field left untouched', () => {
    expect(fieldValue(priority, {})).toBe('yuksek');
  });

  it('takes the default of a field cleared back to empty', () => {
    expect(fieldValue(priority, { priority: '' })).toBe('yuksek');
  });

  it('takes nothing for a field with neither a value nor a default', () => {
    expect(fieldValue(title, {})).toBe('');
    expect(fieldValue(title, { title: '' })).toBe('');
  });

  it('reads only its own field out of the form data', () => {
    expect(fieldValue(title, { priority: 'dusuk' })).toBe('');
    expect(fieldValue(priority, { title: 'Fix the login button' })).toBe('yuksek');
  });
});
