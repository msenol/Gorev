import { GorevDurum, Timestamp } from './common';

export { GorevDurum, GorevOncelik } from './common';

export interface Gorev extends Timestamp {
  id: string;
  baslik: string;
  aciklama: string;
  durum: 'beklemede' | 'devam_ediyor' | 'tamamlandi';
  oncelik: 'dusuk' | 'orta' | 'yuksek';
  proje_id?: string;
  parent_id?: string;
  son_tarih?: string;
  etiketler?: { id: string; isim: string }[];
  proje_name?: string;
  bagimliliklar?: Bagimlilik[];
  alt_gorevler?: Gorev[];
  seviye?: number;
  // Dependency count fields for TreeView display
  bagimli_gorev_sayisi?: number; // Number of dependencies this task has
  tamamlanmamis_bagimlilik_sayisi?: number; // Number of incomplete dependencies
  bu_goreve_bagimli_sayisi?: number; // Number of tasks that depend on this task
}

export interface GorevDetay extends Gorev {
  proje_isim: string;
  bagimliliklar?: Bagimlilik[];
}

export interface GorevHiyerarsi {
  gorev: Gorev;
  parent_tasks: Gorev[]; // Backend sends "parent_tasks" not "ust_gorevler"
  total_subtasks: number;
  completed_subtasks: number;
  in_progress_subtasks: number;
  pending_subtasks: number;
  progress_percentage: number;
}

export interface Bagimlilik {
  kaynak_id: string;
  hedef_id: string;
  baglanti_tip: string;
  hedef_baslik?: string;
  hedef_durum?: GorevDurum;
}
