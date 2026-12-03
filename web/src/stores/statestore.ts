import {
    type Ref,
    ref
} from 'vue';
import type {
    ModelProject
} from '@/ts/types/api';
import {
    defineStore
} from 'pinia';
import {
    request
} from '@janishutz/oidc-login-sdk-browser';

export const useStateStore = defineStore( 'statestore', () => {
    const selectedProject: Ref<number> = ref( -1 );
    const projects: Ref<ModelProject[]> = ref( [] );

    const loadProjects = async () => {
        projects.value = await ( await request.get( '/api/v1/projects/all' ) ).json() as ModelProject[];
    };

    loadProjects();

    return {
        selectedProject,
        projects,
        loadProjects
    };
} );
