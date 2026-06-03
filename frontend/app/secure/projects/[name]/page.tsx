import { notFound } from 'next/navigation';
import { getSecureProject } from '@/lib/api.server';
import { EditProjectForm } from '../_components/edit-project-form';

export default async function EditProjectPage({ params }: { params: Promise<{ name: string }> }) {
  const { name: slug } = await params;
  let project;
  try { project = await getSecureProject(slug); } catch { notFound(); }
  return <EditProjectForm project={project} />;
}
