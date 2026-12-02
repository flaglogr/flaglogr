<script setup lang="ts">
    import {
        useAuthStore
    } from '@/stores/authstore';
    import {
        useTheme
    } from 'vuetify';

    const theme = useTheme();
    const store = useAuthStore();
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
                prepend-icon="mdi-clipboard"
                title="Logs"
                value="logs"
                link
                to="/logs"
            />
            <v-list-item
                prepend-icon="mdi-ab-testing"
                title="A/B Testing"
                value="ab-testing"
                link
                to="/ab-testing"
            />
        </v-list>
        <template #append>
            <v-list density="compact">
                <v-list-item
                    prepend-icon="mdi-cog"
                    title="Settings"
                    value="settings"
                    link
                    to="/settings"
                />
                <v-list-item
                    prepend-icon="mdi-theme-light-dark"
                    title="Theme"
                    @click="theme.toggle()"
                />
            </v-list>
        </template>
    </v-navigation-drawer>
</template>
