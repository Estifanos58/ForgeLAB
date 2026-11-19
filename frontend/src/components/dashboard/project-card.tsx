import React from 'react';
import Link from 'next/link';
import { Project } from '@/lib/api/types';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { ExternalLink, GitBranch, Play, RotateCcw } from 'lucide-react';

interface ProjectCardProps {
  project: Project;
  onRedeploy?: (projectId: string) => void;
  onStart?: (projectId: string) => void;
  actionLoading?: string | null;
}

export function ProjectCard({
  project,
  onRedeploy,
  onStart,
  actionLoading,
}: ProjectCardProps) {
  const isDeploying = ['deploying', 'building', 'starting', 'health_checking', 'cloning', 'queued'].includes(project.status);
  const isRunning = project.status === 'running';
  const isStopped = project.status === 'stopped';
  const wasDeployed = Boolean(project.current_deployment_id || project.status === 'stopped' || project.status === 'failed' || project.status === 'degraded');

  const servicesCount = project.services?.length || 0;

  return (
    <div className="glow-card p-4.5 rounded-lg border border-surface-border bg-gradient-to-b from-surface-elevated/80 to-surface/95 flex flex-col justify-between gap-3 text-xs shadow-sm group">
      <div>
        <div className="flex items-start justify-between gap-2 mb-2">
          <div className="min-w-0 flex-1">
            <Link
              href={`/projects/${project.id}`}
              className="font-bold text-white hover:text-blue-300 text-sm tracking-tight truncate block group-hover:underline"
            >
              {project.name}
            </Link>
            <div className="font-mono text-[11px] text-neutral-400 mt-0.5 truncate">{project.slug}</div>
          </div>
          <Badge status={project.status} />
        </div>

        <div className="space-y-1.5 pt-1.5 font-mono text-[11px] text-neutral-400 border-t border-surface-border/40">
          {project.repository_path && (
            <div className="truncate" title={project.repository_path}>
              <span className="text-neutral-500">path: </span>
              <span className="text-neutral-300">{project.repository_path}</span>
            </div>
          )}
          <div className="flex items-center justify-between text-neutral-400">
            <div className="flex items-center gap-1.5">
              <GitBranch className="w-3 h-3 text-neutral-500 shrink-0" />
              <span>{project.branch}</span>
            </div>
            {servicesCount > 0 && (
              <span className="text-[10px] px-1.5 py-0.2 rounded bg-surface border border-surface-border text-neutral-300">
                {servicesCount} service{servicesCount === 1 ? '' : 's'}
              </span>
            )}
          </div>
        </div>
      </div>

      <div className="pt-2.5 border-t border-surface-border/60 flex flex-col gap-2 font-mono text-[11px]">
        <div className="flex items-center justify-between">
          <div>
            {(project.status === 'running' || project.status === 'degraded' || project.status === 'partially_running') && project.preview_url ? (
              <a
                href={project.preview_url}
                target="_blank"
                rel="noreferrer"
                className="inline-flex items-center gap-1.5 px-2 py-0.5 rounded bg-emerald-500/10 border border-emerald-500/25 text-emerald-300 hover:text-emerald-200 transition-colors shadow-sm"
              >
                <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 shadow-[0_0_6px_#34d399]" />
                <span>{project.port ? `:${project.port}` : 'Live Preview'}</span>
                <ExternalLink className="w-2.5 h-2.5 ml-0.5" />
              </a>
            ) : (
              <span className="text-neutral-500 text-[10px]">No active endpoint</span>
            )}
          </div>

          <Link
            href={`/projects/${project.id}`}
            className="text-neutral-300 hover:text-white font-medium flex items-center gap-1 px-2 py-0.5 rounded hover:bg-surface-elevated transition-colors"
          >
            <span>Manage</span>
            <span className="group-hover:translate-x-0.5 transition-transform">→</span>
          </Link>
        </div>

        {/* Quick Lifecycle Controls on Mobile */}
        {(isStopped || (wasDeployed && !isRunning)) && (
          <div className="flex items-center gap-2 pt-1.5 border-t border-surface-border/40 font-sans">
            {isStopped && onStart && (
              <Button
                size="sm"
                variant="secondary"
                className="h-7 text-xs px-2 flex-1"
                loading={actionLoading === 'start'}
                disabled={actionLoading !== null || isDeploying}
                onClick={() => onStart(project.id)}
                icon={<Play className="w-2.5 h-2.5" />}
              >
                Start
              </Button>
            )}
            {wasDeployed && !isRunning && onRedeploy && (
              <Button
                size="sm"
                variant="outline"
                className="h-7 text-xs px-2 flex-1"
                loading={actionLoading === 'redeploy'}
                disabled={actionLoading !== null || isDeploying}
                onClick={() => onRedeploy(project.id)}
                icon={<RotateCcw className="w-2.5 h-2.5" />}
              >
                Redeploy
              </Button>
            )}
          </div>
        )}
      </div>
    </div>
  );
}

