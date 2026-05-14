import { notFound } from 'next/navigation';
import { getProject } from '@/lib/api.server';
import { EditProjectForm } from '../_components/edit-project-form';

export default async function EditProjectPage({ params }: { params: Promise<{ name: string }> }) {
  const { name } = await params;
  let project;
  try { project = await getProject(name); } catch { notFound(); }
  return <EditProjectForm project={project} />;
}
