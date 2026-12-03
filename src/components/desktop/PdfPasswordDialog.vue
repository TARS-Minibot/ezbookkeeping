<template>
    <v-dialog persistent width="420" v-model="showState">
        <v-card class="dialog-layout-card">
            <v-toolbar color="primary">
                <v-toolbar-title>{{ tt('PDF Password') }}</v-toolbar-title>
            </v-toolbar>
            <v-card-text class="pa-4">
                <div class="text-body-medium mb-3">{{ fileName }}</div>
                <div class="text-body-medium mb-3" :class="{ 'text-error': incorrectPassword }">
                    {{ incorrectPassword ? tt('The password is incorrect. Please try again.') : tt('This PDF is protected with a password. Enter it to open the file.') }}
                </div>
                <v-text-field type="password" autocomplete="off" autofocus
                              persistent-placeholder
                              :label="tt('Password')"
                              :placeholder="tt('Password')"
                              v-model="password"
                              @keyup.enter="confirm" />
            </v-card-text>
            <v-card-actions class="px-4 pb-4">
                <v-spacer></v-spacer>
                <v-btn color="gray" @click="cancel">{{ tt('Cancel') }}</v-btn>
                <v-btn color="primary" :disabled="!password" @click="confirm">{{ tt('Open') }}</v-btn>
            </v-card-actions>
        </v-card>
    </v-dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';

import { useI18n } from '@/locales/helpers.ts';

// PDF statements (fork addition): asks for the password of a protected PDF. The password stays in the browser.
const { tt } = useI18n();

const showState = ref<boolean>(false);
const fileName = ref<string>('');
const incorrectPassword = ref<boolean>(false);
const password = ref<string>('');

let resolveFunc: ((value: string | null) => void) | null = null;

function open(options: { fileName: string, incorrectPassword: boolean }): Promise<string | null> {
    fileName.value = options.fileName;
    incorrectPassword.value = options.incorrectPassword;
    password.value = '';
    showState.value = true;

    return new Promise(resolve => {
        resolveFunc = resolve;
    });
}

function confirm(): void {
    if (!password.value) {
        return;
    }

    const value = password.value;
    password.value = '';
    showState.value = false;
    resolveFunc?.(value);
}

function cancel(): void {
    password.value = '';
    showState.value = false;
    resolveFunc?.(null);
}

defineExpose({
    open
});
</script>
