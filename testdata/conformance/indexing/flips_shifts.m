% flipping, rotating and shifting
A = [1 2; 3 4; 5 6];
disp(fliplr([1 2 3]));
disp(flipud([1; 2])');
disp(fliplr(A));
disp(flipud(A));
disp(flip([1 2 3]));
disp(flip(A));
disp(flip(A, 2));
disp(rot90([1 2; 3 4]));
disp(rot90([1 2; 3 4], 2));
disp(circshift([1 2 3 4 5], 2));
disp(circshift([1 2 3 4 5], -1));
disp(circshift(A, 1));
disp(circshift(A, 1, 2));
disp(fliplr('abc'));
