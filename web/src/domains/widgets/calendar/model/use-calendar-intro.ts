import { nextTick, shallowRef } from 'vue';
import { calendarState } from './calendar-state';

// Первый показ календаря за открытие сайта: карточки появляются с анимацией, именинника встречает салют.
export function useCalendarIntro() {
  const enter = shallowRef(false);

  // play — звать после загрузки людей; party — салют, если сегодня праздник у вошедшего (иначе undefined)
  async function play(party: (() => void) | undefined) {
    if (!calendarState.firstRender)
      return;
    calendarState.firstRender = false;
    if (!matchMedia('(prefers-reduced-motion: reduce)').matches) {
      enter.value = true;
      setTimeout(() => (enter.value = false), 1200);
    }
    if (party) {
      await nextTick();
      setTimeout(party, 450);
    }
  }

  return { enter, play };
}
