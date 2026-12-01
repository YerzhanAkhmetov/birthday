// Публичный API слайса. Repository нужен фичам user-edit и user-access (изменения живут в сервисе фичи).
export { UserRepository } from './api/user.repository';
export { ROLE_OPTIONS, ROLE_OPTIONS_LONG } from './model/user.const';
export type { IUser, IUserCreateDTO, IUserUpdateDTO } from './model/user.dto';
export { useUserService } from './model/user.service';
