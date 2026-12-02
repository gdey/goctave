% num2str formatting details
printf("[%s]\n", num2str([10 200]));
printf("[%s]\n", num2str([1 -2]));
printf("[%s]\n", num2str([1.5 2.5]));
printf("[%s]\n", num2str([pi e]));
printf("[%s]\n", num2str(1 / 3));
printf("[%s]\n", num2str(2 / 3));
printf("[%s]\n", num2str(123.456789));
printf("[%s]\n", num2str(12345.678));
printf("[%s]\n", num2str(1e-5));
printf("[%s]\n", num2str(1 + 2i));
printf("[%s]\n", num2str(3.14159, '%8.3f'));
m = num2str([1 2; 3 4]);
printf("[%s]\n", m(1, :));
printf("[%s]\n", m(2, :));
