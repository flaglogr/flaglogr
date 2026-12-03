<template>
    <v-container class="fill-height d-flex flex-column justify-center" max-width="1100">
        <h1>flaglogr</h1>
        <p>Welcome back, {{ authstore.username }}</p>
        <v-btn @click="openCreateProjectPopup">
            Create Project
        </v-btn>
        <select v-model="statestore.selectedProject">
            <option
                v-for="(item, index) in statestore.projects"
                :key="index"
                :value="index"
            >
                {{ item.name }}
            </option>
        </select>
        <p>
            Selected Project {{ statestore.projects[statestore.selectedProject] }} (idx {{ statestore.selectedProject }})
        </p>
        <create-project v-model="showCreateProject" />
    </v-container>
</template>

<script lang="ts" setup>
    import CreateProject from '@/components/popups/CreateProject.vue';
    import {
        ref
    } from 'vue';
    import {
        useAuthStore
    } from '@/stores/authstore';
    import {
        useStateStore
    } from '@/stores/statestore';

    const showCreateProject = ref( false );
    const authstore = useAuthStore();
    const statestore = useStateStore();

    const openCreateProjectPopup = () => {
        showCreateProject.value = true;
    };
</script>
