<script setup lang="ts">
    import {
        type Ref, ref
    } from 'vue';
    import PopupElement from './PopupElement.vue';
    import {
        request
    } from '@janishutz/oidc-login-sdk-browser';

    const show = defineModel<boolean>();
    const error: Ref<null | string> = ref( null );
    const name = ref( '' );

    const createProject = async () => {
        if ( name.value.length < 3 ) {
            error.value = 'Project name is too short';

            return;
        } else if ( name.value.length > 100 ) {
            error.value = 'Project name is too long';

            return;
        } else if ( !( /^[a-zA-Z0-9_.-]+$/ ).test( name.value ) ) {
            error.value = 'Project name contains invalid characters';

            return;
        }

        try {
            const res = await request.put( '/api/v1/projects/create', JSON.stringify( {
                'name': name.value
            } ) );

            if ( res.ok ) {
                show.value = false;
            } else {
                error.value = `Failed to create new project, status ${ res.status }`;
            }
        } catch ( err ) {
            error.value = `Failed to create new project, error ${ err }`;
        }
    };
</script>

<template>
    <PopupElement v-model="show" max-width="500">
        <h2>Create Project</h2>
        <v-alert
            v-if="error"
            class="mb-4"
            closable
            density="compact"
            type="error"
            @click:close="error = null"
        >
            {{ error }}
        </v-alert>

        <v-text-field
            v-model="name"
            autofocus
            label="Name"
            variant="outlined"
            placeholder="my successful new project"
        />

        <v-btn variant="tonal" prepend-icon="mdi-plus" @click="createProject">
            Create
        </v-btn>
    </PopupElement>
</template>
