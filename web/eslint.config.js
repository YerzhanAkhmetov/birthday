// eslint как в шаблоне Mechta (решение 11): @antfu, порядок блоков template → script → style.
// legacy/ не проверяем: это старые экраны до переноса (шаги Ф1–Ф6), их стиль поменяется при переносе.
import antfu from '@antfu/eslint-config';

export default antfu({
  ignores: ['src/legacy/**', 'dist/**'],
  vue: {
    overrides: {
      'vue/block-order': [
        'error',
        {
          order: ['template', 'script', 'style'],
        },
      ],
      'vue/max-attributes-per-line': [
        'error',
        { singleline: 2 },
      ],
      // текст элемента не переносим на отдельные строки: меняет textContent и может добавить
      // видимый пробел между строчными элементами (вид — 1:1 с макетом, решение 5)
      'vue/singleline-html-element-content-newline': 'off',
      'vue/multiline-html-element-content-newline': 'off',
    },
  },
  stylistic: {
    indent: 2,
    quotes: 'single',
    semi: true,
    overrides: {
      'style/brace-style': [
        'error',
        '1tbs',
        { allowSingleLine: true },
      ],
    },
  },
});
