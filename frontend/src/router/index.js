import Vue from 'vue';
import VueRouter from 'vue-router';

import DashboardView from '@/views/DashboardView.vue';
import SystemsView from '@/views/SystemsView.vue';
import SystemDetailView from '@/views/SystemDetailView.vue';
import TasksView from '@/views/TasksView.vue';
import MilestonesView from '@/views/MilestonesView.vue';
import RoadmapView from '@/views/RoadmapView.vue';
import RisksIssuesView from '@/views/RisksIssuesView.vue';
import TeamView from '@/views/TeamView.vue';
import ReleasesView from '@/views/ReleasesView.vue';
import DocumentsView from '@/views/DocumentsView.vue';
import PresentationView from '@/views/PresentationView.vue';
import CustomerView from '@/views/CustomerView.vue';
import ReportsView from '@/views/ReportsView.vue';

Vue.use(VueRouter);

const routes = [
  { path: '/', name: 'Dashboard', component: DashboardView },
  { path: '/systems', name: 'Systems', component: SystemsView },
  { path: '/systems/:id', name: 'SystemDetail', component: SystemDetailView },
  { path: '/tasks', name: 'Tasks', component: TasksView },
  { path: '/milestones', name: 'Milestones', component: MilestonesView },
  { path: '/roadmap', name: 'Roadmap', component: RoadmapView },
  { path: '/risks-issues', name: 'RisksIssues', component: RisksIssuesView },
  { path: '/team', name: 'Team', component: TeamView },
  { path: '/releases', name: 'Releases', component: ReleasesView },
  { path: '/documents', name: 'Documents', component: DocumentsView },
  { path: '/presentation', name: 'Presentation', component: PresentationView },
  { path: '/customer', name: 'Customer', component: CustomerView },
  { path: '/reports', name: 'Reports', component: ReportsView },
];

const router = new VueRouter({
  mode: 'history',
  base: '/',
  routes,
  scrollBehavior() {
    return { x: 0, y: 0 };
  },
});

export default router;
