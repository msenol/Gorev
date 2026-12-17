const assert = require('assert');
const common = require('../../dist/models/common');
const gorev = require('../../dist/models/gorev');
const proje = require('../../dist/models/proje');
const template = require('../../dist/models/template');

suite('Models Test Suite', () => {
  test('the status, priority and category enums carry the values of the API', () => {
    assert.deepStrictEqual(common.GorevDurum, {
      Beklemede: 'beklemede',
      DevamEdiyor: 'devam_ediyor',
      Tamamlandi: 'tamamlandi',
    });
    assert.deepStrictEqual(common.GorevOncelik, {
      Dusuk: 'dusuk',
      Orta: 'orta',
      Yuksek: 'yuksek',
    });
    assert.deepStrictEqual(common.TemplateKategori, {
      Genel: 'Genel',
      Teknik: 'Teknik',
      Ozellik: 'Özellik',
      Arastirma: 'Araştırma',
      Bug: 'Bug',
      Dokumantasyon: 'Dokümantasyon',
    });
  });

  test('gorev and template re-export the enums their interfaces use', () => {
    assert.strictEqual(gorev.GorevDurum, common.GorevDurum);
    assert.strictEqual(gorev.GorevOncelik, common.GorevOncelik);
    assert.strictEqual(template.TemplateKategori, common.TemplateKategori);
  });

  test('proje is a module of types only', () => {
    assert.deepStrictEqual(proje, {});
  });
});
