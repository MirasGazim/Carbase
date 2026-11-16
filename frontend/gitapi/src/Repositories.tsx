import { useQuery } from '@tanstack/react-query';
import axios from 'axios';

// 1. Описываем тип репозитория
type Repository = {
  id: number;
  full_name: string;
  html_url: string;
};

export default function Repositories() {
  // 2. Функция запроса с типизированным ответом от Axios
  const getRepositories = async (): Promise<Repository[]> => {
    const response = await axios.get<{ items: Repository[] }>(
      "https://api.github.com/search/repositories?q=react"
    );
    return response.data.items;
  };

  // 3. Вызываем useQuery (синтаксис TanStack Query v4/v5)
  const { isLoading, isError, data } = useQuery({
    queryKey: ['repositories'],
    queryFn: getRepositories,
    staleTime: 60 * 1000, // Свежесть данных 1 минута[cite: 31]
  });

  // 4. Условный рендеринг состояний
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