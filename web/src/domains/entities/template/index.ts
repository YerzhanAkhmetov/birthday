// Публичный API слайса: шаблоны сообщений и подстановка в текст. Repository нужен фиче template-edit.
export { TemplateRepository } from './api/template.repository';
export { fill, pickSample } from './lib/fill';
export type { ISample } from './lib/fill';
export { KIND_OPTIONS, VARS } from './model/template.const';
export type { ITemplate, TemplateKind } from './model/template.dto';
export { useTemplateService } from './model/template.service';
