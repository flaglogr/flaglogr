<script setup lang="ts">
    import LogoutProvider from './authz/LogoutProvider.vue';
    import {
        useAuthStore
    } from '@/stores/authstore';
    import {
        useStateStore
    } from '@/stores/statestore';
    import {
        useTheme
    } from 'vuetify';

    const theme = useTheme();
    const store = useAuthStore();
    const stateStore = useStateStore();
</script>

<template>
    <v-navigation-drawer
        expand-on-hover
        permanent
        rail
    >
        <v-list nav>
            <v-list-item
                prepend-avatar="https://cdn.janishutz.com/logo.jpg"
                :subtitle="store.email"
                :title="store.username"
                link
                to="/profile"
            />
        </v-list>

        <v-divider />

        <v-list density="compact" nav>
            <v-list-item
                prepend-icon="mdi-home"
                title="Home"
                value="home"
                link
                to="/"
            />
            <v-list-item
                v-if="stateStore.projects.length > 0"
                prepend-icon="mdi-clipboard"
                title="Logs"
                value="logs"
                link
                to="/logs"
            />
            <v-list-item
                v-if="stateStore.projects.length > 0"
                prepend-icon="mdi-ab-testing"
                title="A/B Testing"
                value="ab-testing"
                link
                to="/ab-testing"
            />
            <v-list-item
                v-if="stateStore.projects.length > 0"
                prepend-icon="mdi-cog"
                title="Project Settings"
                value="project-settings"
                link
                to="/project/settings"
            />
        </v-list>
        <template #append>
            <v-list density="compact">
                <logout-provider :use-list-item="true" />
                <v-list-item
                    prepend-icon="mdi-theme-light-dark"
                    title="Theme"
                    @click="theme.toggle()"
                />
            </v-list>
        </template>
    </v-navigation-drawer>
</template>
