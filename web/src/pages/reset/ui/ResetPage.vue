<template>
  <AuthCard>
    <ResetForm :initial-login="initialLogin" @to-login="toLogin" />
  </AuthCard>
</template>

<script setup lang="ts">
import { ResetForm } from 'domains/features/password-reset';
import { PageName } from 'shared/lib/types/app/pages';
import AuthCard from 'shared/ui/AuthCard.vue';
import { useRoute, useRouter } from 'vue-router';

const route = useRoute();
const router = useRouter();

// ?login= — со входа («Забыли пароль?»), логин уже введён
const initialLogin = typeof route.query.login === 'string'
  ? route.query.login
  : '';

function toLogin(login: string) {
  router.replace({
    name: PageName.LOGIN_PAGE,
    query: login
      ? { login }
      : {},
  });
}
</script>
