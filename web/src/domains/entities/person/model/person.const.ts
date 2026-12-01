import type { Circle } from './person.dto';

export const CIRCLE: Record<Circle, string> = { friend: 'друг', colleague: 'коллега' };
export const CIRCLE_COLOR: Record<Circle, string> = { friend: 'pink', colleague: 'blue' };
// цвет семьи — по порядку создания: не меняется, когда добавили новую
export const FAM_COLOR = ['yellow', 'blue', 'green', 'pink'];

export const LINK_KINDS = [
  'сын',
  'дочь',
  'муж',
  'жена',
  'брат',
  'сестра',
  'мать',
  'отец',
  'внук',
  'внучка',
  'племянник',
  'племянница',
];
