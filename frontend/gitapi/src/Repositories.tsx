import { useQuery } from '@tanstack/react-query';
import axios from 'axios';
type Repository = {
  id: number;
  full_name: string;
  html_url: string;
};

export default function Repositories() {
  const getRepositories = async (): Promise<Repository[]> => {
    const response = await axios.get<{ items: Repository[] }>(
      "https://api.github.com/search/repositories?q=react"
    );
    return response.data.items;
  };

  const { isLoading, isError, data } = useQuery({
    queryKey: ['repositories'],
    queryFn: getRepositories,
    staleTime: 60 * 1000,
  });
  if (isLoading) {
    return <p>Loading...</p>;
  }

  if (isError) {
    return <p>Error...</p>;
  }

  return (
    <table>
      <tbody>
        {data?.map(repo => (
          <tr key={repo.id}>
            <td>{repo.full_name}</td>
            <td>
              <a href={repo.html_url} target="_blank" rel="noreferrer">
                {repo.html_url}
              </a>
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}