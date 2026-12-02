import type { ITemplateCreateDTO, ITemplateListDTO, ITemplateUpdateDTO } from '../model/template.dto';
import { api, listQuery } from 'shared/api/http';

// Единственное место, где живут URL-ы /template*. Бизнес-логики, записи в store и тостов здесь нет.
export class TemplateRepository {
  static fetchTemplates() {
    return api<ITemplateListDTO>('GET', `/template${listQuery({ 'list_params.sort': 'id' })}`);
  }

  static createTemplate(body: ITemplateCreateDTO) {
    return api<void>('POST', '/template', body);
  }

  static updateTemplate(id: number, body: ITemplateUpdateDTO) {
    return api<void>('PUT', `/template/${id}`, body);
  }

  static deleteTemplate(id: number) {
    return api<void>('DELETE', `/template/${id}`);
  }
}
