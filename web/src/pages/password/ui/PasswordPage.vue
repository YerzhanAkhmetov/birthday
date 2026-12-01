<template>
  <AuthCard>
    <PasswordForm @saved="onSaved" @logout="onLogout" />
  </AuthCard>
</template>

<script setup lang="ts">
import { logout } from 'domains/entities/auth';
import { PasswordForm } from 'domains/features/password-change';
import { PageName } from 'shared/lib/types/app/pages';
import AuthCard from 'shared/ui/AuthCard.vue';
import { useRouter } from 'vue-router';

const router = useRouter();

function onSaved() {
  router.replace({ name: PageName.CALENDAR_PAGE });
}

async function onLogout() {
  await logout();
  router.replace({ name: PageName.LOGIN_PAGE });
}
</script>
