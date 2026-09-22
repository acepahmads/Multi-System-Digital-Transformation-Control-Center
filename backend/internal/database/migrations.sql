-- Multi-System Digital Transformation Control Center
-- Production MySQL / MariaDB Schema Definition
-- Supports Multi-tenancy, Systems, Projects, Modules, Features, Tasks, Milestones, Risks, Issues, Releases, Documents

CREATE DATABASE IF NOT EXISTS `control_center` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
USE `control_center`;

-- 1. Tenants Table
CREATE TABLE IF NOT EXISTS `tenants` (
    `id` VARCHAR(36) PRIMARY KEY,
    `name` VARCHAR(255) NOT NULL,
    `slug` VARCHAR(100) UNIQUE NOT NULL,
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 2. Users Table
CREATE TABLE IF NOT EXISTS `users` (
    `id` VARCHAR(36) PRIMARY KEY,
    `tenant_id` VARCHAR(36) NOT NULL,
    `name` VARCHAR(255) NOT NULL,
    `email` VARCHAR(255) UNIQUE NOT NULL,
    `password` VARCHAR(255) DEFAULT '',
    `role` VARCHAR(50) DEFAULT 'Developer',
    `avatar` VARCHAR(255) DEFAULT '',
    `title` VARCHAR(100) DEFAULT '',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_users_tenant` (`tenant_id`),
    CONSTRAINT `fk_users_tenant` FOREIGN KEY (`tenant_id`) REFERENCES `tenants` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 3. Systems Table
CREATE TABLE IF NOT EXISTS `systems` (
    `id` VARCHAR(36) PRIMARY KEY,
    `tenant_id` VARCHAR(36) NOT NULL,
    `code` VARCHAR(20) NOT NULL,
    `name` VARCHAR(255) NOT NULL,
    `description` TEXT,
    `category` VARCHAR(100),
    `owner` VARCHAR(255),
    `status` VARCHAR(50) DEFAULT 'ON TRACK',
    `progress` DECIMAL(5,2) DEFAULT 0.00,
    `current_phase` VARCHAR(100) DEFAULT 'Development',
    `current_milestone` VARCHAR(255),
    `target_completion` VARCHAR(50),
    `start_date` VARCHAR(50),
    `risk_level` VARCHAR(50) DEFAULT 'Low',
    `icon` VARCHAR(50) DEFAULT 'layers',
    `color` VARCHAR(50) DEFAULT '#2563eb',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_systems_tenant` (`tenant_id`),
    INDEX `idx_systems_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 4. Projects Table
CREATE TABLE IF NOT EXISTS `projects` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36) NOT NULL,
    `name` VARCHAR(255) NOT NULL,
    `description` TEXT,
    `owner` VARCHAR(255),
    `status` VARCHAR(50) DEFAULT 'ON TRACK',
    `progress` DECIMAL(5,2) DEFAULT 0.00,
    `target_date` VARCHAR(50),
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_projects_system` (`system_id`),
    CONSTRAINT `fk_projects_system` FOREIGN KEY (`system_id`) REFERENCES `systems` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 5. Modules Table
CREATE TABLE IF NOT EXISTS `modules` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36) NOT NULL,
    `project_id` VARCHAR(36),
    `code` VARCHAR(20),
    `name` VARCHAR(255) NOT NULL,
    `description` TEXT,
    `progress` DECIMAL(5,2) DEFAULT 0.00,
    `status` VARCHAR(50) DEFAULT 'IN PROGRESS',
    `order_index` INT DEFAULT 0,
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_modules_system` (`system_id`),
    INDEX `idx_modules_project` (`project_id`),
    CONSTRAINT `fk_modules_system` FOREIGN KEY (`system_id`) REFERENCES `systems` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 6. Features Table
CREATE TABLE IF NOT EXISTS `features` (
    `id` VARCHAR(36) PRIMARY KEY,
    `module_id` VARCHAR(36) NOT NULL,
    `name` VARCHAR(255) NOT NULL,
    `description` TEXT,
    `progress` DECIMAL(5,2) DEFAULT 0.00,
    `status` VARCHAR(50) DEFAULT 'TODO',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_features_module` (`module_id`),
    CONSTRAINT `fk_features_module` FOREIGN KEY (`module_id`) REFERENCES `modules` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 7. Tasks Table
CREATE TABLE IF NOT EXISTS `tasks` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36) NOT NULL,
    `project_id` VARCHAR(36),
    `module_id` VARCHAR(36),
    `feature_id` VARCHAR(36),
    `title` VARCHAR(255) NOT NULL,
    `description` TEXT,
    `owner` VARCHAR(255),
    `team` VARCHAR(100),
    `priority` VARCHAR(50) DEFAULT 'Medium',
    `status` VARCHAR(50) DEFAULT 'TODO',
    `progress` DECIMAL(5,2) DEFAULT 0.00,
    `start_date` VARCHAR(50),
    `due_date` VARCHAR(50),
    `git_branch` VARCHAR(255),
    `pull_request` VARCHAR(255),
    `environment` VARCHAR(100) DEFAULT 'Development',
    `release_tag` VARCHAR(50),
    `order_index` INT DEFAULT 0,
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_tasks_system` (`system_id`),
    INDEX `idx_tasks_module` (`module_id`),
    INDEX `idx_tasks_status` (`status`),
    INDEX `idx_tasks_priority` (`priority`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 8. Subtasks Table
CREATE TABLE IF NOT EXISTS `subtasks` (
    `id` VARCHAR(36) PRIMARY KEY,
    `task_id` VARCHAR(36) NOT NULL,
    `title` VARCHAR(255) NOT NULL,
    `is_completed` BOOLEAN DEFAULT FALSE,
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_subtasks_task` (`task_id`),
    CONSTRAINT `fk_subtasks_task` FOREIGN KEY (`task_id`) REFERENCES `tasks` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 9. Milestones Table
CREATE TABLE IF NOT EXISTS `milestones` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36) NOT NULL,
    `name` VARCHAR(255) NOT NULL,
    `description` TEXT,
    `target_date` VARCHAR(50) NOT NULL,
    `status` VARCHAR(50) DEFAULT 'Upcoming',
    `progress` DECIMAL(5,2) DEFAULT 0.00,
    `owner` VARCHAR(255),
    `related_system` VARCHAR(255),
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_milestones_system` (`system_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 10. Roadmap Items Table
CREATE TABLE IF NOT EXISTS `roadmap_items` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36) NOT NULL,
    `name` VARCHAR(255) NOT NULL,
    `phase` VARCHAR(100),
    `quarter` VARCHAR(20),
    `start_month` INT DEFAULT 1,
    `end_month` INT DEFAULT 12,
    `progress` DECIMAL(5,2) DEFAULT 0.00,
    `status` VARCHAR(50) DEFAULT 'In Progress',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_roadmap_system` (`system_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 11. Risks Table
CREATE TABLE IF NOT EXISTS `risks` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36) NOT NULL,
    `project_id` VARCHAR(36),
    `title` VARCHAR(255) NOT NULL,
    `description` TEXT,
    `impact` VARCHAR(50),
    `probability` VARCHAR(50),
    `severity` VARCHAR(50),
    `owner` VARCHAR(255),
    `mitigation` TEXT,
    `status` VARCHAR(50) DEFAULT 'Identified',
    `due_date` VARCHAR(50),
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_risks_system` (`system_id`),
    INDEX `idx_risks_severity` (`severity`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 12. Issues Table
CREATE TABLE IF NOT EXISTS `issues` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36) NOT NULL,
    `project_id` VARCHAR(36),
    `task_id` VARCHAR(36),
    `title` VARCHAR(255) NOT NULL,
    `description` TEXT,
    `severity` VARCHAR(50) DEFAULT 'High',
    `owner` VARCHAR(255),
    `status` VARCHAR(50) DEFAULT 'OPEN',
    `resolution` TEXT,
    `created_date` VARCHAR(50),
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_issues_system` (`system_id`),
    INDEX `idx_issues_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 13. Team Members Table
CREATE TABLE IF NOT EXISTS `team_members` (
    `id` VARCHAR(36) PRIMARY KEY,
    `name` VARCHAR(255) NOT NULL,
    `role` VARCHAR(100) NOT NULL,
    `team` VARCHAR(100),
    `avatar` VARCHAR(255),
    `email` VARCHAR(255),
    `active_tasks` INT DEFAULT 0,
    `completed_tasks` INT DEFAULT 0,
    `workload` INT DEFAULT 0,
    `current_project` VARCHAR(255),
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 14. Releases Table
CREATE TABLE IF NOT EXISTS `releases` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36) NOT NULL,
    `version` VARCHAR(50) NOT NULL,
    `stage` VARCHAR(50) DEFAULT 'Development',
    `release_date` VARCHAR(50),
    `environment` VARCHAR(100),
    `features` TEXT,
    `bug_fixes` TEXT,
    `status` VARCHAR(50) DEFAULT 'Scheduled',
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_releases_system` (`system_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 15. Documents Table
CREATE TABLE IF NOT EXISTS `documents` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36) NOT NULL,
    `project_id` VARCHAR(36),
    `title` VARCHAR(255) NOT NULL,
    `type` VARCHAR(50),
    `version` VARCHAR(50) DEFAULT '1.0',
    `author` VARCHAR(255),
    `status` VARCHAR(50) DEFAULT 'Approved',
    `url` VARCHAR(500),
    `summary` TEXT,
    `updated_at` DATETIME DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX `idx_documents_system` (`system_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 16. Activities Table
CREATE TABLE IF NOT EXISTS `activities` (
    `id` VARCHAR(36) PRIMARY KEY,
    `system_id` VARCHAR(36),
    `type` VARCHAR(50),
    `title` VARCHAR(255) NOT NULL,
    `description` TEXT,
    `actor` VARCHAR(255),
    `timestamp` VARCHAR(50),
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

-- 17. Notifications Table
CREATE TABLE IF NOT EXISTS `notifications` (
    `id` VARCHAR(36) PRIMARY KEY,
    `user_id` VARCHAR(36),
    `title` VARCHAR(255) NOT NULL,
    `message` TEXT NOT NULL,
    `type` VARCHAR(50),
    `is_read` BOOLEAN DEFAULT FALSE,
    `link` VARCHAR(255),
    `created_at` DATETIME DEFAULT CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
