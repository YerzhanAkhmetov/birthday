// Шаблоны сообщений бота (решение 13): «в день рождения» и «напоминание заранее».

export type TemplateKind = 'day' | 'before';

export interface ITemplateDTO {
  id: string;
  name: string;
  kind: TemplateKind;
  text: string;
}

export interface ITemplateListDTO {
  results: ITemplateDTO[];
}

export interface ITemplateCreateDTO {
  name: string;
  kind: TemplateKind;
  text: string;
}

// Вид шаблона после создания не меняется (на бэке Update без kind).
export interface ITemplateUpdateDTO {
  name: string;
  text: string;
}

export interface ITemplate {
  id: number;
  name: string;
  kind: TemplateKind;
  text: string;
}

export function toTemplate(dto: ITemplateDTO): ITemplate {
  return {
    id: +dto.id,
    name: dto.name,
    kind: dto.kind,
    text: dto.text,
  };
}
