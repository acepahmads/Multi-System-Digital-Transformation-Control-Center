<template>
  <div v-if="system" class="space-y-6 animate-in fade-in duration-200">
    <!-- Breadcrumb & Top Actions -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 text-xs">
      <div class="flex items-center space-x-2 text-slate-500">
        <router-link to="/systems" class="hover:text-blue-600 transition-colors flex items-center">
          <AppIcon name="chevron-left" size="14" className="mr-1" />
          Systems Portfolio
        </router-link>
        <span>/</span>
        <span class="font-semibold text-slate-800">{{ system.name }}</span>
      </div>

      <!-- Top Action Buttons -->
      <div class="flex items-center space-x-2">
        <button
          type="button"
          @click="openEditModal"
          class="inline-flex items-center px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-white border border-slate-200 text-slate-700 hover:bg-slate-50 transition-colors shadow-2xs cursor-pointer"
        >
          <AppIcon name="edit" size="14" className="mr-1.5" />
          Edit System
        </button>
        <button
          type="button"
          @click="showDeleteSystemModal = true"
          class="inline-flex items-center px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-rose-50 border border-rose-200 text-rose-700 hover:bg-rose-100 transition-colors shadow-2xs cursor-pointer"
        >
          <AppIcon name="trash" size="14" className="mr-1.5" />
          Delete System
        </button>
      </div>
    </div>

    <!-- System Header Banner -->
    <div class="bg-white border border-slate-200/80 rounded-2xl p-6 shadow-card">
      <div class="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-6">
        <div class="flex items-start space-x-4">
          <div
            class="w-14 h-14 rounded-2xl flex items-center justify-center text-white text-xl font-bold shadow-md shrink-0"
            :style="{ backgroundColor: system.color || '#2563eb' }"
          >
            <AppIcon :name="system.icon || 'layers'" size="28" />
          </div>

          <div>
            <div class="flex items-center space-x-3 mb-1">
              <span class="font-mono text-xs font-bold px-2 py-0.5 rounded bg-slate-100 text-slate-700">
                {{ system.code }}
              </span>
              <span class="text-xs font-medium text-slate-500 bg-slate-50 px-2 py-0.5 rounded border border-slate-200">
                {{ system.category }}
              </span>
              <HealthBadge :status="system.status" />
            </div>

            <h1 class="text-2xl font-extrabold text-slate-900 tracking-tight">{{ system.name }}</h1>
            <p class="text-xs text-slate-500 mt-1 max-w-3xl leading-relaxed">
              {{ system.description }}
            </p>
          </div>
        </div>

        <!-- Overall Progress Ring / Meter -->
        <div class="bg-slate-50 border border-slate-200/80 rounded-2xl p-4 lg:w-72 shrink-0">
          <div class="flex justify-between items-center mb-1.5">
            <span class="text-xs font-bold uppercase tracking-wider text-slate-500">Overall Progress</span>
            <span class="text-xl font-black text-slate-900">{{ Math.round(system.progress) }}%</span>
          </div>
          <ProgressBar :progress="system.progress" :showLabel="false" size="lg" />
          <div class="mt-3 flex items-center justify-between text-[11px] text-slate-500">
            <span>Phase: <strong class="text-slate-800">{{ system.current_phase }}</strong></span>
            <span>Due: <strong class="text-slate-800">{{ system.target_completion }}</strong></span>
          </div>
        </div>
      </div>

      <!-- Quick Metadata Grid (Section 7 Overview) -->
      <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-3 mt-6 pt-5 border-t border-slate-100 text-xs">
        <div class="bg-slate-50/70 p-3 rounded-xl">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-0.5">System Owner</span>
          <span class="font-semibold text-slate-800 truncate block">{{ system.owner }}</span>
        </div>
        <div class="bg-slate-50/70 p-3 rounded-xl">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-0.5">Start Date</span>
          <span class="font-semibold text-slate-800 truncate block">{{ system.start_date || 'Jan 2026' }}</span>
        </div>
        <div class="bg-slate-50/70 p-3 rounded-xl">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-0.5">Current Milestone</span>
          <span class="font-semibold text-blue-600 truncate block" :title="system.current_milestone">
            {{ system.current_milestone || 'In Development' }}
          </span>
        </div>
        <div class="bg-slate-50/70 p-3 rounded-xl">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-0.5">Modules Count</span>
          <span class="font-bold text-slate-900 block">{{ system.modules_count || (system.modules ? system.modules.length : 0) }}</span>
        </div>
        <div class="bg-slate-50/70 p-3 rounded-xl">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-0.5">Active Tasks</span>
          <span class="font-bold text-slate-900 block">{{ system.tasks_count || 0 }}</span>
        </div>
        <div class="bg-slate-50/70 p-3 rounded-xl">
          <span class="text-[10px] uppercase font-bold text-slate-400 block mb-0.5">Risk Level</span>
          <span :class="['font-bold', system.risk_level === 'Critical' || system.risk_level === 'High' ? 'text-rose-600' : 'text-slate-800']">
            {{ system.risk_level || 'Low' }}
          </span>
        </div>
      </div>
    </div>

    <!-- Navigation Tabs for Deep Dive -->
    <div class="border-b border-slate-200">
      <nav class="flex space-x-6 text-xs font-semibold">
        <button
          v-for="tab in tabs"
          :key="tab.id"
          type="button"
          :class="[
            'pb-3 relative transition-colors cursor-pointer',
            activeTab === tab.id
              ? 'text-blue-600 border-b-2 border-blue-600'
              : 'text-slate-500 hover:text-slate-900'
          ]"
          @click="activeTab = tab.id"
        >
          {{ tab.name }}
          <span v-if="tab.count !== undefined" class="ml-1.5 bg-slate-100 text-slate-600 px-1.5 py-0.5 rounded-full text-[10px]">
            {{ tab.count }}
          </span>
        </button>
      </nav>
    </div>

    <!-- TAB 1: MODULES & FEATURES (Section 7 Modules Progress Bars) -->
    <div v-if="activeTab === 'modules'" class="space-y-4">
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div>
          <h3 class="text-sm font-bold text-slate-900">Functional Modules & Progress Breakdown</h3>
          <p class="text-xs text-slate-500">Each module calculates its progress bottom-up from feature tasks</p>
        </div>
        <div class="flex items-center space-x-2">
          <button
            v-if="system.modules && system.modules.length > 0"
            type="button"
            @click="showDeleteAllModulesModal = true"
            class="inline-flex items-center px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-rose-50 border border-rose-200 text-rose-700 hover:bg-rose-100 transition-colors cursor-pointer shadow-2xs"
            title="Delete All Modules in this System"
          >
            <AppIcon name="trash" size="14" className="mr-1.5" />
            Delete All
          </button>
          <button
            type="button"
            @click="showAddModuleModal = true"
            class="inline-flex items-center px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 shadow-2xs transition-colors cursor-pointer"
          >
            <AppIcon name="plus" size="14" className="mr-1.5" />
            Add Module
          </button>
        </div>
      </div>

      <div class="bg-white border border-slate-200/80 rounded-2xl shadow-card divide-y divide-slate-100">
        <div
          v-for="mod in system.modules"
          :key="mod.id"
          class="p-4 hover:bg-slate-50/50 transition-colors group"
        >
          <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3 mb-2">
            <div class="flex items-center space-x-3">
              <span class="font-mono text-xs font-bold text-slate-400 bg-slate-100 px-2 py-0.5 rounded">
                {{ mod.code || 'MOD' }}
              </span>
              <div>
                <h4 class="text-xs font-bold text-slate-900">{{ mod.name }}</h4>
                <p class="text-[11px] text-slate-500">{{ mod.description }}</p>
              </div>
            </div>

            <div class="flex items-center space-x-3 shrink-0">
              <span :class="['text-[11px] font-semibold px-2 py-0.5 rounded-full', mod.status === 'COMPLETED' ? 'bg-emerald-50 text-emerald-700' : 'bg-blue-50 text-blue-700']">
                {{ mod.status }}
              </span>
              <span class="font-black text-sm text-slate-900 w-12 text-right">
                {{ Math.round(mod.progress) }}%
              </span>
              <button
                type="button"
                class="p-1.5 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer"
                title="Delete Module"
                @click.stop="openDeleteModuleModal(mod)"
              >
                <AppIcon name="trash" size="14" />
              </button>
            </div>
          </div>

          <!-- Progress Bar -->
          <div class="w-full bg-slate-100 rounded-full h-2 overflow-hidden">
            <div
              :class="['h-full rounded-full transition-all duration-500', mod.progress === 100 ? 'bg-emerald-500' : mod.progress < 40 ? 'bg-amber-500' : 'bg-blue-600']"
              :style="{ width: `${mod.progress}%` }"
            ></div>
          </div>

          <!-- Sub-features if present (Section 8 Hierarchy) -->
          <div v-if="mod.features && mod.features.length > 0" class="mt-3 pl-6 border-l-2 border-slate-100 space-y-1.5">
            <div
              v-for="feat in mod.features"
              :key="feat.id"
              class="flex items-center justify-between text-xs py-1 text-slate-600"
            >
              <div class="flex items-center space-x-2">
                <span class="w-1.5 h-1.5 rounded-full bg-slate-300"></span>
                <span>{{ feat.name }}</span>
              </div>
              <span class="font-medium text-slate-500 text-[11px]">{{ Math.round(feat.progress) }}%</span>
            </div>
          </div>
        </div>

        <div v-if="!system.modules || system.modules.length === 0" class="p-8 text-center text-xs text-slate-400">
          No modules registered for this system yet. Click "Add Module" to start structuring.
        </div>
      </div>
    </div>

    <!-- TAB 2: MILESTONES (Section 12) -->
    <div v-else-if="activeTab === 'milestones'" class="space-y-4">
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div>
          <h3 class="text-sm font-bold text-slate-900">System Milestone Timeline</h3>
          <span class="text-xs text-slate-500">{{ system.milestones ? system.milestones.length : 0 }} Milestones Defined</span>
        </div>
        <div v-if="system.milestones && system.milestones.length > 0" class="flex items-center space-x-2">
          <button
            type="button"
            @click="showDeleteAllMilestonesModal = true"
            class="inline-flex items-center px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-rose-50 border border-rose-200 text-rose-700 hover:bg-rose-100 transition-colors cursor-pointer shadow-2xs"
          >
            <AppIcon name="trash" size="14" className="mr-1.5" />
            Delete All
          </button>
        </div>
      </div>

      <div class="bg-white border border-slate-200/80 rounded-2xl p-5 shadow-card space-y-4">
        <div
          v-for="mls in system.milestones"
          :key="mls.id"
          class="flex items-start justify-between p-3.5 rounded-xl border border-slate-100 bg-slate-50/50 hover:bg-white transition-all group"
        >
          <div class="flex items-start space-x-4 flex-1">
            <div class="w-8 h-8 rounded-lg bg-blue-50 text-blue-600 flex items-center justify-center font-bold text-xs shrink-0">
              <AppIcon name="flag" size="16" />
            </div>
            <div class="flex-1">
              <div class="flex items-center justify-between">
                <h4 class="text-xs font-bold text-slate-900">{{ mls.name }}</h4>
                <span class="text-xs font-semibold text-slate-700">{{ mls.target_date }}</span>
              </div>
              <p class="text-[11px] text-slate-500 mt-0.5">{{ mls.description }}</p>
              <div class="mt-2 flex items-center space-x-3 text-[11px]">
                <span class="text-slate-400">Owner: {{ mls.owner }}</span>
                <span :class="['font-semibold px-2 py-0.5 rounded-full', mls.status === 'Completed' ? 'bg-emerald-100 text-emerald-700' : 'bg-blue-100 text-blue-700']">
                  {{ mls.status }}
                </span>
              </div>
            </div>
          </div>
          <button
            type="button"
            class="p-1.5 ml-3 rounded-lg text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition-colors cursor-pointer shrink-0"
            title="Delete Milestone"
            @click.stop="openDeleteMilestoneModal(mls)"
          >
            <AppIcon name="trash" size="14" />
          </button>
        </div>

        <div v-if="!system.milestones || system.milestones.length === 0" class="p-8 text-center text-xs text-slate-400">
          No milestones defined for this system.
        </div>
      </div>
    </div>

    <!-- TAB 3: RELEASES (Section 18) -->
    <div v-else-if="activeTab === 'releases'" class="space-y-4">
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div>
          <h3 class="text-sm font-bold text-slate-900">Releases & Deployment Pipeline</h3>
          <span class="text-xs text-slate-500">Stages: Development &rarr; QA &rarr; UAT &rarr; Approved &rarr; Production</span>
        </div>
        <div v-if="system.releases && system.releases.length > 0" class="flex items-center space-x-2">
          <button
            type="button"
            @click="showDeleteAllReleasesModal = true"
            class="inline-flex items-center px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-rose-50 border border-rose-200 text-rose-700 hover:bg-rose-100 transition-colors cursor-pointer shadow-2xs"
          >
            <AppIcon name="trash" size="14" className="mr-1.5" />
            Delete All
          </button>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div
          v-for="rel in system.releases"
          :key="rel.id"
          class="bg-white border border-slate-200/80 rounded-2xl p-4 shadow-card hover:shadow-card-hover transition-all relative group"
        >
          <div class="flex items-center justify-between mb-2">
            <span class="text-xs font-mono font-bold bg-blue-50 text-blue-700 px-2.5 py-1 rounded-lg">
              {{ rel.version }}
            </span>
            <div class="flex items-center space-x-2">
              <span class="text-xs font-semibold px-2.5 py-0.5 rounded-full bg-emerald-50 text-emerald-700 border border-emerald-200">
                ● {{ rel.stage }}
              </span>
            </div>
          </div>

          <div class="space-y-1.5 text-xs mt-3">
            <div>
              <span class="text-[10px] uppercase font-bold text-slate-400 block">Features Included</span>
              <p class="text-slate-700 text-[11px] leading-relaxed">{{ rel.features }}</p>
            </div>
            <div v-if="rel.bug_fixes" class="pt-2 border-t border-slate-50">
              <span class="text-[10px] uppercase font-bold text-slate-400 block">Bug Fixes</span>
              <p class="text-slate-500 text-[11px] leading-relaxed">{{ rel.bug_fixes }}</p>
            </div>
          </div>

          <div class="mt-3 pt-2.5 border-t border-slate-100 flex items-center justify-between text-[11px] text-slate-400">
            <span>Env: {{ rel.environment }}</span>
            <span>Target: {{ rel.release_date }}</span>
          </div>
        </div>

        <div v-if="!system.releases || system.releases.length === 0" class="col-span-2 p-8 text-center text-xs text-slate-400 bg-white border border-slate-200/80 rounded-2xl shadow-card">
          No releases recorded for this system.
        </div>
      </div>
    </div>

    <!-- TAB 4: DOCUMENTS (Section 19) -->
    <div v-else-if="activeTab === 'documents'" class="space-y-4">
      <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
        <div>
          <h3 class="text-sm font-bold text-slate-900">System Architecture & Specifications</h3>
          <span class="text-xs text-slate-500">PRD, Architecture, API, Database Specs</span>
        </div>
        <div v-if="system.documents && system.documents.length > 0" class="flex items-center space-x-2">
          <button
            type="button"
            @click="showDeleteAllDocumentsModal = true"
            class="inline-flex items-center px-3.5 py-1.5 rounded-xl text-xs font-semibold bg-rose-50 border border-rose-200 text-rose-700 hover:bg-rose-100 transition-colors cursor-pointer shadow-2xs"
          >
            <AppIcon name="trash" size="14" className="mr-1.5" />
            Delete All
          </button>
        </div>
      </div>

      <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
        <div
          v-for="doc in system.documents"
          :key="doc.id"
          class="bg-white border border-slate-200/80 rounded-2xl p-4 shadow-card hover:border-slate-300 transition-all text-xs relative group"
        >
          <div class="flex items-center justify-between mb-2">
            <span class="font-semibold text-blue-600 bg-blue-50 px-2 py-0.5 rounded text-[10px] uppercase">
              {{ doc.type }}
            </span>
            <span class="text-slate-400 text-[11px]">v{{ doc.version }}</span>
          </div>
          <h4 class="font-bold text-slate-900 text-sm mb-1">{{ doc.title }}</h4>
          <p class="text-slate-500 text-[11px] leading-relaxed mb-3">{{ doc.summary }}</p>

          <div class="flex items-center justify-between pt-2 border-t border-slate-100 text-[11px]">
            <span class="text-slate-400">Author: {{ doc.author }}</span>
            <a
              v-if="doc.url"
              :href="doc.url"
              target="_blank"
              class="text-blue-600 font-semibold hover:underline flex items-center"
            >
              Open Doc <AppIcon name="external-link" size="12" className="ml-1" />
            </a>
          </div>
        </div>

        <div v-if="!system.documents || system.documents.length === 0" class="col-span-2 p-8 text-center text-xs text-slate-400 bg-white border border-slate-200/80 rounded-2xl shadow-card">
          No documents registered for this system.
        </div>
      </div>
    </div>

    <!-- 1. ADD MODULE MODAL -->
    <Modal
      :isOpen="showAddModuleModal"
      title="Add New Module"
      :subtitle="`Register module under ${system.name}`"
      @close="showAddModuleModal = false"
    >
      <form @submit.prevent="createModule" class="space-y-4 text-xs">
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Module Code</label>
          <input
            v-model="newModule.code"
            type="text"
            required
            placeholder="e.g. 09, MOD-09"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Module Name</label>
          <input
            v-model="newModule.name"
            type="text"
            required
            placeholder="e.g. AI Question Generator"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          />
        </div>
        <div>
          <label class="block font-semibold text-slate-700 mb-1">Description</label>
          <textarea
            v-model="newModule.description"
            rows="3"
            placeholder="Module functionality and capabilities..."
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
          ></textarea>
        </div>

        <div class="flex justify-end space-x-2 pt-4 border-t border-slate-100">
          <button
            type="button"
            @click="showAddModuleModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 transition-colors shadow-xs cursor-pointer"
          >
            Create Module
          </button>
        </div>
      </form>
    </Modal>

    <!-- 2. DELETE ALL MODULES MODAL -->
    <Modal
      :isOpen="showDeleteAllModulesModal"
      title="Delete ALL Modules"
      maxWidth="md"
      @close="showDeleteAllModulesModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-200 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-200 text-rose-700 flex items-center justify-center font-black text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-black text-rose-900 text-sm">Hapus Semua Modul pada {{ system.name }}?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Anda akan menghapus seluruh <strong class="font-bold">{{ system.modules ? system.modules.length : 0 }} modul</strong> beserta seluruh fitur dan task terkait pada sistem ini secara permanen.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 border border-slate-100 rounded-xl p-3 text-slate-600 space-y-1.5">
          <p class="font-semibold text-slate-700">Dampak Penghapusan:</p>
          <ul class="space-y-1 list-disc list-inside text-slate-600">
            <li>Semua modul terdaftar ({{ system.modules ? system.modules.length : 0 }} modul) akan dihapus</li>
            <li>Sub-fitur dan task yang berafiliasi dengan modul akan terhapus</li>
            <li>Overall progress sistem akan di-reset menjadi <strong>0%</strong></li>
          </ul>
        </div>

        <div class="flex justify-end space-x-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="showDeleteAllModulesModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="confirmDeleteAllModules"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Hapus Semua Modul
          </button>
        </div>
      </div>
    </Modal>

    <!-- 3. DELETE SINGLE MODULE MODAL -->
    <Modal
      :isOpen="showDeleteModuleModal"
      title="Delete Module Confirmation"
      maxWidth="md"
      @close="showDeleteModuleModal = false"
    >
      <div v-if="deleteMod" class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-100 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-100 text-rose-600 flex items-center justify-center font-bold text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-bold text-rose-900 text-sm">Hapus Modul {{ deleteMod.name }}?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Modul <strong class="font-bold">{{ deleteMod.name }}</strong> (Kode: {{ deleteMod.code || 'MOD' }}) beserta fitur-fitur dan task terkait di dalamnya akan dihapus permanen.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 p-3 rounded-xl border border-slate-100 space-y-1 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">Kode Modul:</span>
            <span class="font-mono font-bold text-slate-800">{{ deleteMod.code || '-' }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Progress:</span>
            <span class="font-semibold text-slate-800">{{ Math.round(deleteMod.progress) }}%</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Status:</span>
            <span class="font-semibold text-slate-800">{{ deleteMod.status }}</span>
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="showDeleteModuleModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="confirmDeleteModule"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Hapus Modul
          </button>
        </div>
      </div>
    </Modal>

    <!-- 4. DELETE SYSTEM MODAL -->
    <Modal
      :isOpen="showDeleteSystemModal"
      title="Delete System Confirmation"
      maxWidth="md"
      @close="showDeleteSystemModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-100 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-100 text-rose-600 flex items-center justify-center font-bold text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-bold text-rose-900 text-sm">Hapus Seluruh Sistem Ini?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Anda akan menghapus sistem <strong class="font-bold">{{ system.name }} ({{ system.code }})</strong>. Seluruh modul, task, milestone, rilis, dan dokumen terkait akan dihapus secara permanen.
            </p>
          </div>
        </div>

        <div class="bg-slate-50 p-3 rounded-xl border border-slate-100 space-y-1 text-slate-600">
          <div class="flex justify-between">
            <span class="text-slate-400">System Code:</span>
            <span class="font-mono font-bold text-slate-800">{{ system.code }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Category:</span>
            <span class="font-semibold text-slate-800">{{ system.category }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-slate-400">Owner:</span>
            <span class="font-semibold text-slate-800">{{ system.owner }}</span>
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="showDeleteSystemModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="confirmDeleteSystem"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Ya, Hapus Sistem
          </button>
        </div>
      </div>
    </Modal>

    <!-- 5. EDIT SYSTEM MODAL -->
    <Modal
      :isOpen="showEditModal"
      title="Edit System Parameters"
      :subtitle="editSys ? `Modifying ${editSys.name} (${editSys.code})` : ''"
      maxWidth="xl"
      @close="showEditModal = false"
    >
      <form v-if="editSys" @submit.prevent="updateSystem" class="space-y-4 text-xs">
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">System Code *</label>
            <input
              v-model="editSys.code"
              type="text"
              required
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 font-mono"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">System Name *</label>
            <input
              v-model="editSys.name"
              type="text"
              required
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Category</label>
            <select
              v-model="editSys.category"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Education">Education</option>
              <option value="Civic & Smart City">Civic & Smart City</option>
              <option value="Fintech">Fintech</option>
              <option value="Supply Chain">Supply Chain</option>
              <option value="Environmental & IoT">Environmental & IoT</option>
              <option value="AI & Data Science">AI & Data Science</option>
              <option value="Hardware & Firmware">Hardware & Firmware</option>
              <option value="Enterprise Integration">Enterprise Integration</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Health Status</label>
            <select
              v-model="editSys.status"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer font-semibold"
            >
              <option value="ON TRACK">ON TRACK</option>
              <option value="AT RISK">AT RISK</option>
              <option value="BLOCKED">BLOCKED</option>
            </select>
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Risk Level</label>
            <select
              v-model="editSys.risk_level"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-2 text-slate-800 focus:outline-none focus:border-blue-500 cursor-pointer"
            >
              <option value="Low">Low</option>
              <option value="Medium">Medium</option>
              <option value="High">High</option>
              <option value="Critical">Critical</option>
            </select>
          </div>
        </div>

        <div>
          <label class="block font-semibold text-slate-700 mb-1">Description</label>
          <textarea
            v-model="editSys.description"
            rows="2.5"
            class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500 leading-relaxed"
          ></textarea>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Owner / Lead</label>
            <input
              v-model="editSys.owner"
              type="text"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Current Phase</label>
            <input
              v-model="editSys.current_phase"
              type="text"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Target Completion</label>
            <input
              v-model="editSys.target_completion"
              type="text"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
        </div>

        <div class="grid grid-cols-3 gap-3">
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Progress (%)</label>
            <input
              v-model.number="editSys.progress"
              type="number"
              min="0"
              max="100"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Current Milestone</label>
            <input
              v-model="editSys.current_milestone"
              type="text"
              class="w-full bg-slate-50 border border-slate-200 rounded-lg px-3 py-2 text-slate-800 focus:outline-none focus:border-blue-500"
            />
          </div>
          <div>
            <label class="block font-semibold text-slate-700 mb-1">Accent Color</label>
            <div class="flex items-center space-x-2">
              <input
                v-model="editSys.color"
                type="color"
                class="w-9 h-9 p-0.5 rounded-lg border border-slate-200 cursor-pointer bg-white"
              />
              <input
                v-model="editSys.color"
                type="text"
                class="w-full bg-slate-50 border border-slate-200 rounded-lg px-2.5 py-1.5 font-mono text-slate-700 text-xs"
              />
            </div>
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-4 border-t border-slate-100">
          <button
            type="button"
            @click="showEditModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Cancel
          </button>
          <button
            type="submit"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-blue-600 text-white hover:bg-blue-700 transition-colors shadow-xs cursor-pointer"
          >
            Update System
          </button>
        </div>
      </form>
    </Modal>

    <!-- 6. DELETE ALL MILESTONES MODAL -->
    <Modal
      :isOpen="showDeleteAllMilestonesModal"
      title="Delete ALL Milestones"
      maxWidth="md"
      @close="showDeleteAllMilestonesModal = false"
    >
      <div class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-200 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-200 text-rose-700 flex items-center justify-center font-black text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-black text-rose-900 text-sm">Hapus Semua Milestone pada {{ system.name }}?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Semua <strong class="font-bold">{{ system.milestones ? system.milestones.length : 0 }} milestone</strong> pada sistem ini akan dihapus.
            </p>
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="showDeleteAllMilestonesModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="confirmDeleteAllMilestones"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Hapus Semua Milestone
          </button>
        </div>
      </div>
    </Modal>

    <!-- 7. DELETE SINGLE MILESTONE MODAL -->
    <Modal
      :isOpen="showDeleteMilestoneModal"
      title="Delete Milestone Confirmation"
      maxWidth="md"
      @close="showDeleteMilestoneModal = false"
    >
      <div v-if="deleteMls" class="space-y-4 text-xs">
        <div class="p-3.5 bg-rose-50 border border-rose-100 rounded-xl flex items-start space-x-3">
          <div class="w-8 h-8 rounded-lg bg-rose-100 text-rose-600 flex items-center justify-center font-bold text-sm shrink-0">
            !
          </div>
          <div>
            <h4 class="font-bold text-rose-900 text-sm">Hapus Milestone: {{ deleteMls.name }}?</h4>
            <p class="text-rose-700 mt-1 leading-relaxed">
              Target Date: {{ deleteMls.target_date }}
            </p>
          </div>
        </div>

        <div class="flex justify-end space-x-2 pt-3 border-t border-slate-100">
          <button
            type="button"
            @click="showDeleteMilestoneModal = false"
            class="px-4 py-2 rounded-xl text-xs font-semibold text-slate-600 hover:bg-slate-100 transition-colors cursor-pointer"
          >
            Batal
          </button>
          <button
            type="button"
            @click="confirmDeleteMilestone"
            class="px-4 py-2 rounded-xl text-xs font-semibold bg-rose-600 text-white hover:bg-rose-700 transition-colors shadow-xs cursor-pointer"
          >
            Hapus Milestone
          </button>
        </div>
      </div>
    </Modal>
  </div>
</template>

<script>
import AppIcon from '../components/common/AppIcon.vue';
import HealthBadge from '../components/common/HealthBadge.vue';
import ProgressBar from '../components/common/ProgressBar.vue';
import Modal from '../components/common/Modal.vue';
import api from '@/api/client';

export default {
  name: 'SystemDetailView',
  components: { AppIcon, HealthBadge, ProgressBar, Modal },
  data() {
    return {
      system: null,
      activeTab: 'modules',

      // Modals
      showAddModuleModal: false,
      showDeleteAllModulesModal: false,
      showDeleteModuleModal: false,
      showDeleteSystemModal: false,
      showEditModal: false,
      showDeleteAllMilestonesModal: false,
      showDeleteMilestoneModal: false,

      // Selected items
      deleteMod: null,
      deleteMls: null,
      editSys: null,

      newModule: {
        code: '',
        name: '',
        description: '',
        progress: 0,
        status: 'IN PROGRESS',
      },
    };
  },
  computed: {
    tabs() {
      if (!this.system) return [];
      return [
        { id: 'modules', name: 'Modules & Features', count: this.system.modules ? this.system.modules.length : 0 },
        { id: 'milestones', name: 'Milestones', count: this.system.milestones ? this.system.milestones.length : 0 },
        { id: 'releases', name: 'Releases', count: this.system.releases ? this.system.releases.length : 0 },
        { id: 'documents', name: 'Documents & Architecture', count: this.system.documents ? this.system.documents.length : 0 },
      ];
    },
  },
  mounted() {
    this.fetchSystemDetail();
  },
  methods: {
    async fetchSystemDetail() {
      try {
        const id = this.$route.params.id;
        const res = await api.get(`/systems/${id}`);
        this.system = res.data;
      } catch (e) {
        console.error('Failed to fetch system details', e);
      }
    },

    // 1. ADD MODULE
    async createModule() {
      try {
        await api.post('/modules', {
          ...this.newModule,
          system_id: this.system.id,
        });
        this.showAddModuleModal = false;
        this.fetchSystemDetail();
        this.newModule = {
          code: '',
          name: '',
          description: '',
          progress: 0,
          status: 'IN PROGRESS',
        };
      } catch (e) {
        console.error('Failed to create module', e);
        alert('Failed to create module: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // 2. DELETE ALL MODULES
    async confirmDeleteAllModules() {
      if (!this.system) return;
      try {
        try {
          await api.delete(`/systems/${this.system.id}/modules/delete-all`);
        } catch (e) {
          try {
            await api.post(`/systems/${this.system.id}/modules/delete-all`);
          } catch (e2) {
            await api.delete('/modules/delete-all', { params: { system_id: this.system.id } });
          }
        }
        this.showDeleteAllModulesModal = false;
        await this.fetchSystemDetail();
      } catch (e) {
        console.error('Failed to delete all modules', e);
        alert('Gagal hapus semua modul: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // 3. DELETE SINGLE MODULE
    openDeleteModuleModal(mod) {
      this.deleteMod = mod;
      this.showDeleteModuleModal = true;
    },
    async confirmDeleteModule() {
      if (!this.deleteMod) return;
      try {
        try {
          await api.delete(`/modules/${this.deleteMod.id}`);
        } catch (e) {
          await api.post(`/modules/${this.deleteMod.id}/delete`);
        }
        this.showDeleteModuleModal = false;
        this.deleteMod = null;
        await this.fetchSystemDetail();
      } catch (e) {
        console.error('Failed to delete module', e);
        alert('Gagal hapus modul: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // 4. DELETE SYSTEM
    async confirmDeleteSystem() {
      if (!this.system) return;
      try {
        try {
          await api.delete(`/systems/${this.system.id}`);
        } catch (e) {
          await api.post(`/systems/${this.system.id}/delete`);
        }
        this.showDeleteSystemModal = false;
        this.$router.push('/systems');
      } catch (e) {
        console.error('Failed to delete system', e);
        alert('Gagal hapus sistem: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // 5. EDIT SYSTEM
    openEditModal() {
      this.editSys = JSON.parse(JSON.stringify(this.system));
      this.showEditModal = true;
    },
    async updateSystem() {
      if (!this.editSys) return;
      try {
        await api.put(`/systems/${this.editSys.id}`, this.editSys);
        this.showEditModal = false;
        await this.fetchSystemDetail();
      } catch (e) {
        console.error('Failed to update system', e);
        alert('Gagal update sistem: ' + (e.response && e.response.data && e.response.data.error || e.message));
      }
    },

    // 6. DELETE ALL MILESTONES
    async confirmDeleteAllMilestones() {
      if (!this.system || !this.system.milestones) return;
      try {
        for (const mls of this.system.milestones) {
          try {
            await api.delete(`/milestones/${mls.id}`);
          } catch (e) {
            await api.post(`/milestones/${mls.id}/delete`);
          }
        }
        this.showDeleteAllMilestonesModal = false;
        await this.fetchSystemDetail();
      } catch (e) {
        console.error('Failed to delete all milestones', e);
      }
    },

    // 7. DELETE SINGLE MILESTONE
    openDeleteMilestoneModal(mls) {
      this.deleteMls = mls;
      this.showDeleteMilestoneModal = true;
    },
    async confirmDeleteMilestone() {
      if (!this.deleteMls) return;
      try {
        try {
          await api.delete(`/milestones/${this.deleteMls.id}`);
        } catch (e) {
          await api.post(`/milestones/${this.deleteMls.id}/delete`);
        }
        this.showDeleteMilestoneModal = false;
        this.deleteMls = null;
        await this.fetchSystemDetail();
      } catch (e) {
        console.error('Failed to delete milestone', e);
      }
    },
  },
};
</script>
