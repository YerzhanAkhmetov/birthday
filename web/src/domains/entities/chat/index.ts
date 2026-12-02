// Публичный API слайса: чаты Telegram. Repository нужен фичам chat-edit, chat-actions, recipients (изменения живут в сервисах фич).
export { ChatRepository } from './api/chat.repository';
export { sentText } from './lib/sent-text';
export { BEFORE_OPTIONS, CHAT_COLOR } from './model/chat.const';
export type { IChat, IChatSaveDTO } from './model/chat.dto';
export { useChatService } from './model/chat.service';
