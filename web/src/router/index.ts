/**
 * router/index.ts
 *
 * Manual routes for ./src/pages/*.vue
 */

// Composables
import {
    createRouter, createWebHistory
} from 'vue-router';
import {
    auth
} from '@janishutz/oidc-login-sdk-browser';
import {
    loadUserProfile
} from '@/ts/util/user';
import {
    useAuthStore
} from '@/stores/authstore';

const router = createRouter( {
    'history': createWebHistory( import.meta.env.BASE_URL ),
    'routes': [
        {
            'path': '/',
            'name': 'home',
            'component': () => import( '@/pages/HomeView.vue' ),
            'meta': {
                'title': 'Home',
                'auth': true
            }
        },
        {
            'path': '/ab-testing',
            'name': 'abtesting',
            'component': () => import( '@/pages/ABTesting.vue' ),
            'meta': {
                'title': 'A/B testing',
                'auth': true
            }
        },
        {
            'path': '/logs',
            'name': 'logs',
            'component': () => import( '@/pages/LogsViewer.vue' ),
            'meta': {
                'title': 'Logs',
                'auth': true
            }
        },
        {
            'path': '/profile',
            'name': 'profile',
            'component': () => import( '@/pages/ProfileView.vue' ),
            'meta': {
                'title': 'Profile',
                'auth': true
            }
        },
        {
            'path': '/project/settings',
            'name': 'project-settings',
            'component': () => import( '@/pages/ProjectSettings.vue' ),
            'meta': {
                'title': 'Project Settings',
                'auth': true
            }
        },
        {
            'path': '/login',
            'name': 'login',
            'component': () => import( '@/pages/LoginPage.vue' ),
            'meta': {
                'title': 'Login',
                'auth': false
            }
        }

    ]
} );


router.beforeEach( async to => {
    const store = useAuthStore();

    if ( to.meta.auth && !store.isAuth ) {
        try {
            store.isAuth = await auth.check();
        } catch {
            store.isAuth = false;
        }

        if ( !store.isAuth ) {
            return {
                'name': 'login'
            };
        } else {
            loadUserProfile();
        }
    } else if ( to.name === 'login' && store.isAuth ) {
        return {
            'name': 'home'
        };
    }
} );

router.afterEach( to => {
    window.scrollTo( {
        'top': 0,
        'behavior': 'smooth'
    } );
    document.title = to.meta.title ? to.meta.title + ' - flaglogr' : 'flaglogr';
    // NProgress.done();
} );

export default router;
