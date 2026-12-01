<template>
  <AuthCard>
    <LoginForm :initial-login="initialLogin" @entered="onEntered" />
  </AuthCard>
</template>

<script setup lang="ts">
import type { IMeDTO } from 'shared/model/auth.dto';
import { LoginForm } from 'domains/features/login';
import { PageName } from 'shared/lib/types/app/pages';
import AuthCard from 'shared/ui/AuthCard.vue';
import { useRoute, useRouter } from 'vue-router';

const route = useRoute();
const router = useRouter();

// ?login= — после «Пароль изменён» логин уже введён
const initialLogin = typeof route.query.login === 'string'
  ? route.query.login
  : '';

function onEntered(me: IMeDTO) {
  router.replace({
    name: me.must_change_password ? PageName.PASSWORD_PAGE : PageName.CALENDAR_PAGE,
  });
}
</script>
